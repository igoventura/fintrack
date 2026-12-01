export type PeriodKey = string // 'YYYY-MM'

export interface Period {
  key: PeriodKey
  from: string // 'YYYY-MM-DD'
  to: string // 'YYYY-MM-DD'
  label: string // e.g. 'December 2026'
  subLabel?: string // e.g. 'Nov 11 – Dec 10 · closes Dec 10'
}

const PERIOD_KEY_RE = /^\d{4}-(0[1-9]|1[0-2])$/

const monthYearFormatter = new Intl.DateTimeFormat('en', {
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
})

const shortMonthDayFormatter = new Intl.DateTimeFormat('en', {
  month: 'short',
  day: 'numeric',
  timeZone: 'UTC',
})

const shortMonthDayYearFormatter = new Intl.DateTimeFormat('en', {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
  timeZone: 'UTC',
})

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

function formatYMD(year: number, month: number, day: number): string {
  return `${String(year).padStart(4, '0')}-${pad2(month)}-${pad2(day)}`
}

function parseKey(key: PeriodKey): { year: number; month: number } {
  const [y, m] = key.split('-').map(Number)
  return { year: y, month: m }
}

function daysInMonth(year: number, month: number): number {
  return new Date(Date.UTC(year, month, 0)).getUTCDate()
}

function clampedDay(year: number, month: number, day: number): number {
  return Math.min(Math.max(1, day), daysInMonth(year, month))
}

function addDays(
  year: number,
  month: number,
  day: number,
  delta: number,
): {
  year: number
  month: number
  day: number
} {
  const d = new Date(Date.UTC(year, month - 1, day + delta))
  return {
    year: d.getUTCFullYear(),
    month: d.getUTCMonth() + 1,
    day: d.getUTCDate(),
  }
}

function monthLabel(year: number, month: number): string {
  return monthYearFormatter.format(new Date(Date.UTC(year, month - 1, 1)))
}

export function isValidPeriodKey(value: string | null | undefined): value is PeriodKey {
  return typeof value === 'string' && PERIOD_KEY_RE.test(value)
}

export function currentMonthKey(today: Date = new Date()): PeriodKey {
  return `${today.getFullYear()}-${pad2(today.getMonth() + 1)}`
}

export function shiftKey(key: PeriodKey, delta: number): PeriodKey {
  const { year, month } = parseKey(key)
  const totalMonths = year * 12 + (month - 1) + delta
  const nextYear = Math.floor(totalMonths / 12)
  const nextMonth = (((totalMonths % 12) + 12) % 12) + 1
  return `${String(nextYear).padStart(4, '0')}-${pad2(nextMonth)}`
}

export function monthPeriod(key: PeriodKey): Period {
  const { year, month } = parseKey(key)
  const lastDay = daysInMonth(year, month)
  return {
    key,
    from: formatYMD(year, month, 1),
    to: formatYMD(year, month, lastDay),
    label: monthLabel(year, month),
  }
}

export function currentStatementKey(closeDay: number, today: Date = new Date()): PeriodKey {
  const year = today.getFullYear()
  const month = today.getMonth() + 1
  const day = today.getDate()
  const key = `${String(year).padStart(4, '0')}-${pad2(month)}`
  const thisClose = clampedDay(year, month, closeDay)
  return day <= thisClose ? key : shiftKey(key, 1)
}

export function statementPeriod(key: PeriodKey, closeDay: number): Period {
  const { year, month } = parseKey(key)
  const closeD = clampedDay(year, month, closeDay)
  const prev = parseKey(shiftKey(key, -1))
  const prevCloseD = clampedDay(prev.year, prev.month, closeDay)
  const start = addDays(prev.year, prev.month, prevCloseD, 1)

  const startDate = new Date(Date.UTC(start.year, start.month - 1, start.day))
  const endDate = new Date(Date.UTC(year, month - 1, closeD))
  const crossYear = start.year !== year
  const startText = crossYear
    ? shortMonthDayYearFormatter.format(startDate)
    : shortMonthDayFormatter.format(startDate)
  const endText = crossYear
    ? shortMonthDayYearFormatter.format(endDate)
    : shortMonthDayFormatter.format(endDate)
  const closesText = shortMonthDayFormatter.format(endDate)

  return {
    key,
    from: formatYMD(start.year, start.month, start.day),
    to: formatYMD(year, month, closeD),
    label: monthLabel(year, month),
    subLabel: `${startText} – ${endText} · closes ${closesText}`,
  }
}
