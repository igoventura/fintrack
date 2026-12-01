// Money helpers shared by account and transaction screens. The API stores
// integer minor units (cents); these helpers only format for display and parse
// user input.

export function formatMoney(minor: number, currency: string): string {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency: currency || 'BRL',
    }).format(minor / 100)
  } catch {
    return `${currency} ${(minor / 100).toFixed(2)}`
  }
}

// "1.234,56" / "1234.56" / "-80" -> 123456 / 123456 / -8000.
// Returns null when the text is not a valid 2-decimal amount.
export function parseMoneyToMinor(raw: string): number | null {
  let value = raw.trim()
  if (!value) return null

  // pt-BR style: drop thousands dots, then accept a comma as the decimal mark.
  if (value.includes(',')) {
    value = value.replace(/\./g, '').replace(',', '.')
  }

  if (!/^-?\d+(\.\d{0,2})?$/.test(value)) return null

  const negative = value.startsWith('-')
  const [whole, fraction = ''] = value.replace('-', '').split('.')
  const cents = Number(whole) * 100 + Number((fraction + '00').slice(0, 2))
  if (!Number.isSafeInteger(cents)) return null
  return negative ? -cents : cents
}

export function minorToInput(minor: number | null | undefined): string {
  if (minor == null) return ''
  const sign = minor < 0 ? '-' : ''
  const absolute = Math.abs(minor)
  return `${sign}${Math.floor(absolute / 100)}.${String(absolute % 100).padStart(2, '0')}`
}

export function accountTypeLabel(type: string): string {
  return type.replace('_', ' ')
}
