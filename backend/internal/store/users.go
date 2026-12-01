package store

import (
	"context"
	"fmt"
)

// User is the app-side mirror of a Supabase auth user.
type User struct {
	ID          string
	SupabaseID  string
	Email       string
	DisplayName string
}

// EnsureUser resolves a Supabase `sub` to the local user row, creating it on
// first sight and refreshing the mirrored profile fields afterwards.
func (s *Store) EnsureUser(ctx context.Context, supabaseID, email, displayName string) (User, error) {
	var name *string
	if displayName != "" {
		name = &displayName
	}

	const query = `
		INSERT INTO users (supabase_id, email, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (supabase_id) DO UPDATE
		SET email        = EXCLUDED.email,
		    display_name = COALESCE(NULLIF(EXCLUDED.display_name, ''), users.display_name),
		    updated_at   = now()
		RETURNING id, supabase_id, email, COALESCE(display_name, '')`

	var u User
	err := s.pool.QueryRow(ctx, query, supabaseID, email, name).
		Scan(&u.ID, &u.SupabaseID, &u.Email, &u.DisplayName)
	if err != nil {
		return User{}, fmt.Errorf("ensure user: %w", err)
	}
	return u, nil
}
