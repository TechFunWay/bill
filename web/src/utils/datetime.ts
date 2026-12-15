export interface ParsedLocalDateTime {
  year: number
  month: number
  day: number
  hour: number
  minute: number
}

export type CalendarMode = 'date' | 'datetime'

const pad2 = (value: number) => String(value).padStart(2, '0')

export function daysInMonth(year: number, month: number) {
  return new Date(year, month, 0).getDate()
}

/** 解析原生 date / datetime-local 的本地时间字符串，不经过时区换算。 */
export function parseLocalInput(value: string): ParsedLocalDateTime | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2})(?::\d{2})?)?$/.exec((value || '').trim())
  if (!match) return null
  const year = Number(match[1]), month = Number(match[2]), day = Number(match[3])
  const hour = match[4] === undefined ? 0 : Number(match[4])
  const minute = match[5] === undefined ? 0 : Number(match[5])
  if (year < 1000 || month < 1 || month > 12 || day < 1 || day > daysInMonth(year, month)) return null
  if (hour > 23 || minute > 59) return null
  return { year, month, day, hour, minute }
}

export function formatDateInput(year: number, month: number, day: number) {
  return `${year}-${pad2(month)}-${pad2(day)}`
}

export function formatDateTimeInput(year: number, month: number, day: number, hour = 0, minute = 0) {
  return `${formatDateInput(year, month, day)}T${pad2(hour)}:${pad2(minute)}`
}

/** 月份切换，跨年自动进位（month 为 1-12）。 */
export function shiftMonth(year: number, month: number, delta: number) {
  const index = year * 12 + (month - 1) + delta
  return { year: Math.floor(index / 12), month: ((index % 12) + 12) % 12 + 1 }
}

/** 返回周一到周日排列的月历格子，null 表示前后月的占位。 */
export function monthGrid(year: number, month: number): Array<number | null> {
  const offset = (new Date(year, month - 1, 1).getDay() + 6) % 7
  const cells: Array<number | null> = Array.from({ length: offset }, () => null)
  for (let day = 1; day <= daysInMonth(year, month); day += 1) cells.push(day)
  while (cells.length % 7 !== 0) cells.push(null)
  return cells
}

/** 小时/分钟加减按钮的循环步进：23 + 1 → 0，0 - 1 → 23。 */
export function stepTimePart(value: number, limit: number, delta: number) {
  return ((value + delta) % limit + limit) % limit
}

export function parseTimePart(text: string, max: number): number | null {
  const trimmed = String(text ?? '').trim()
  if (!/^\d{1,2}$/.test(trimmed)) return null
  const value = Number(trimmed)
  return value >= 0 && value <= max ? value : null
}

export function formatLocalInputDisplay(value: string, mode: CalendarMode) {
  const parsed = parseLocalInput(value)
  if (!parsed) return ''
  const date = `${parsed.year}年${parsed.month}月${parsed.day}日`
  return mode === 'datetime' ? `${date} ${pad2(parsed.hour)}:${pad2(parsed.minute)}` : date
}
