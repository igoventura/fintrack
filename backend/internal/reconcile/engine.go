// Package reconcile implements the deterministic matching engine that links
// synced bank transactions to manual entries (docs/assets/reconciliation.md).
package reconcile

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/igoventura/fintrack/backend/internal/store"
)

const (
	// DefaultDateWindowDays is the default ±days window for amount+date matching.
	DefaultDateWindowDays = 3
	// DefaultDescriptionThreshold is the minimum normalized similarity [0,1]
	// required to emit an amount+description suggestion.
	DefaultDescriptionThreshold = 0.60

	confidenceExternalID = 1.00
	confidenceAmountDate = 0.90
)

// EngineStore is the persistence contract used by Engine.
type EngineStore interface {
	ListPendingSyncedForAccount(ctx context.Context, accountID string) ([]store.Transaction, error)
	ListUnmatchedManualForAccount(ctx context.Context, accountID string) ([]store.Transaction, error)
	SaveAutoMatch(ctx context.Context, syncedTxID, manualTxID, method string, confidence float64) (store.ReconciliationMatch, error)
	ReplaceSuggestions(ctx context.Context, syncedTxID string, suggestions []store.SuggestionInput) error
}

// Config configures the matching engine thresholds.
type Config struct {
	DateWindowDays       int
	DescriptionThreshold float64
}

// Result summarizes one reconciliation pass over an account.
type Result struct {
	Matched   int
	Suggested int
	Unmatched int
}

// Engine runs the priority-ordered reconciliation rules over an account's
// pending synced transactions.
type Engine struct {
	store EngineStore
	cfg   Config
}

// NewEngine constructs an Engine with sensible defaults when Config fields are
// zero.
func NewEngine(st EngineStore, cfg Config) *Engine {
	if cfg.DateWindowDays <= 0 {
		cfg.DateWindowDays = DefaultDateWindowDays
	}
	if cfg.DescriptionThreshold <= 0 {
		cfg.DescriptionThreshold = DefaultDescriptionThreshold
	}
	return &Engine{store: st, cfg: cfg}
}

// ReconcileAccount satisfies openfinance.Reconciler so sync runs reconciliation
// automatically after importing transactions.
func (e *Engine) ReconcileAccount(ctx context.Context, accountID string) error {
	_, err := e.RunAccount(ctx, accountID)
	return err
}

// RunAccount evaluates all pending posted synced transactions for accountID
// against unmatched non-scheduled manual transactions in the same account.
func (e *Engine) RunAccount(ctx context.Context, accountID string) (Result, error) {
	syncedTxs, err := e.store.ListPendingSyncedForAccount(ctx, accountID)
	if err != nil {
		return Result{}, fmt.Errorf("list pending synced: %w", err)
	}
	if len(syncedTxs) == 0 {
		return Result{}, nil
	}

	manualTxs, err := e.store.ListUnmatchedManualForAccount(ctx, accountID)
	if err != nil {
		return Result{}, fmt.Errorf("list unmatched manual: %w", err)
	}

	usedManual := make(map[string]bool)
	var res Result

	for _, st := range syncedTxs {
		// Defensive scope check in case a custom EngineStore returns non-posted rows.
		if st.Source != "synced" || st.Status != "posted" {
			continue
		}

		// Rule 1: Exact external_id (applies even to transfers).
		if st.ExternalID != nil && strings.TrimSpace(*st.ExternalID) != "" {
			extID := strings.TrimSpace(*st.ExternalID)
			var cands []store.Transaction
			for _, mt := range manualTxs {
				if usedManual[mt.ID] || mt.Status == "scheduled" {
					continue
				}
				if mt.ExternalID != nil && strings.TrimSpace(*mt.ExternalID) == extID {
					cands = append(cands, mt)
				}
			}
			if len(cands) == 1 {
				if _, err := e.store.SaveAutoMatch(ctx, st.ID, cands[0].ID, store.ReconcileMethodExternalID, confidenceExternalID); err != nil {
					return res, fmt.Errorf("auto-match external_id %s: %w", st.ID, err)
				}
				usedManual[cands[0].ID] = true
				res.Matched++
				continue
			}
			if len(cands) > 1 {
				sugs := make([]store.SuggestionInput, 0, len(cands))
				for _, c := range cands {
					sugs = append(sugs, store.SuggestionInput{
						ManualTransactionID: c.ID,
						Confidence:          confidenceExternalID,
						Method:              store.ReconcileMethodExternalID,
					})
				}
				if err := e.store.ReplaceSuggestions(ctx, st.ID, sugs); err != nil {
					return res, fmt.Errorf("save external_id suggestions %s: %w", st.ID, err)
				}
				res.Suggested += len(sugs)
				continue
			}
		}

		// Transfers are excluded from rules 2 and 3.
		if st.Type == "transfer" {
			if err := e.store.ReplaceSuggestions(ctx, st.ID, nil); err != nil {
				return res, fmt.Errorf("clear transfer suggestions %s: %w", st.ID, err)
			}
			res.Unmatched++
			continue
		}

		// Rule 2: Same account, same signed amount, date within ±DateWindowDays.
		var dateCands []store.Transaction
		for _, mt := range manualTxs {
			if usedManual[mt.ID] || mt.Status == "scheduled" || mt.Type == "transfer" {
				continue
			}
			if mt.Amount != st.Amount {
				continue
			}
			days, ok := absDaysBetween(st.Date, mt.Date)
			if ok && days <= e.cfg.DateWindowDays {
				dateCands = append(dateCands, mt)
			}
		}
		if len(dateCands) == 1 {
			if _, err := e.store.SaveAutoMatch(ctx, st.ID, dateCands[0].ID, store.ReconcileMethodAmountDate, confidenceAmountDate); err != nil {
				return res, fmt.Errorf("auto-match amount_date %s: %w", st.ID, err)
			}
			usedManual[dateCands[0].ID] = true
			res.Matched++
			continue
		}
		if len(dateCands) > 1 {
			sugs := make([]store.SuggestionInput, 0, len(dateCands))
			for _, c := range dateCands {
				sugs = append(sugs, store.SuggestionInput{
					ManualTransactionID: c.ID,
					Confidence:          confidenceAmountDate,
					Method:              store.ReconcileMethodAmountDate,
				})
			}
			if err := e.store.ReplaceSuggestions(ctx, st.ID, sugs); err != nil {
				return res, fmt.Errorf("save amount_date suggestions %s: %w", st.ID, err)
			}
			res.Suggested += len(sugs)
			continue
		}

		// Rule 3: Same amount + normalized description similarity >= threshold (always suggestion).
		var descSugs []store.SuggestionInput
		stDesc := deref(st.Description)
		for _, mt := range manualTxs {
			if usedManual[mt.ID] || mt.Status == "scheduled" || mt.Type == "transfer" {
				continue
			}
			if mt.Amount != st.Amount {
				continue
			}
			sim := DescriptionSimilarity(stDesc, deref(mt.Description))
			if sim >= e.cfg.DescriptionThreshold {
				descSugs = append(descSugs, store.SuggestionInput{
					ManualTransactionID: mt.ID,
					Confidence:          sim,
					Method:              store.ReconcileMethodDescription,
				})
			}
		}
		if len(descSugs) > 0 {
			if err := e.store.ReplaceSuggestions(ctx, st.ID, descSugs); err != nil {
				return res, fmt.Errorf("save description suggestions %s: %w", st.ID, err)
			}
			res.Suggested += len(descSugs)
			continue
		}

		// Rule 4: Unmatched (clear any stale suggestions).
		if err := e.store.ReplaceSuggestions(ctx, st.ID, nil); err != nil {
			return res, fmt.Errorf("clear stale suggestions %s: %w", st.ID, err)
		}
		res.Unmatched++
	}

	return res, nil
}

// DescriptionSimilarity computes a normalized Levenshtein similarity score in
// [0, 1] rounded to 2 decimal places.
func DescriptionSimilarity(a, b string) float64 {
	na := normalizeDescription(a)
	nb := normalizeDescription(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1
	}
	ra := []rune(na)
	rb := []rune(nb)
	dist := levenshtein(ra, rb)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	sim := 1.0 - float64(dist)/float64(maxLen)
	if sim < 0 {
		return 0
	}
	return math.Round(sim*100) / 100
}

func normalizeDescription(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		r = foldAccent(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func foldAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	default:
		return r
	}
}

func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min(del, min(ins, sub))
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func absDaysBetween(dateA, dateB string) (int, bool) {
	ta, err := time.Parse("2006-01-02", dateA)
	if err != nil {
		return 0, false
	}
	tb, err := time.Parse("2006-01-02", dateB)
	if err != nil {
		return 0, false
	}
	diff := ta.Sub(tb)
	if diff < 0 {
		diff = -diff
	}
	return int(diff.Hours() / 24), true
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
