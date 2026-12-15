import { describe, expect, it } from 'vitest'
import { formatDateInput, formatDateTimeInput, formatLocalInputDisplay, monthGrid, parseLocalInput, parseTimePart, shiftMonth, stepTimePart } from './datetime'

describe('local date-time parsing', () => {
  it('parses date and datetime-local strings without timezone drift', () => {
    expect(parseLocalInput('2026-12-15T08:05')).toEqual({ year: 2026, month: 12, day: 15, hour: 8, minute: 5 })
    expect(parseLocalInput('2026-12-15')).toMatchObject({ year: 2026, month: 12, day: 15, hour: 0, minute: 0 })
    expect(parseLocalInput('')).toBeNull()
    expect(parseLocalInput('2026-02-30T10:00')).toBeNull()
    expect(parseLocalInput('2026-12-15T24:00')).toBeNull()
    expect(parseLocalInput('2026-12-15T10:60')).toBeNull()
  })

  it('formats and displays values for the picker', () => {
    expect(formatDateInput(2026, 2, 3)).toBe('2026-02-03')
    expect(formatDateTimeInput(2026, 2, 3, 4, 5)).toBe('2026-02-03T04:05')
    expect(formatDateTimeInput(2026, 2, 3, 4, 5)).toBe('2026-02-03T04:05')
    expect(formatLocalInputDisplay('2026-12-15T08:05', 'datetime')).toBe('2026年12月15日 08:05')
    expect(formatLocalInputDisplay('2026-12-15', 'date')).toBe('2026年12月15日')
    expect(formatLocalInputDisplay('', 'datetime')).toBe('')
  })
})

describe('month calendar', () => {
  it('builds a Monday-first grid with trailing placeholders', () => {
    const cells = monthGrid(2026, 12)
    expect(cells[0]).toBeNull()
    expect(cells[1]).toBe(1)
    expect(cells[31]).toBe(31)
    expect(cells.length % 7).toBe(0)
    expect(cells.filter(day => day !== null)).toHaveLength(31)
  })

  it('handles leap February and month boundaries', () => {
    expect(monthGrid(2028, 2).filter(day => day !== null)).toHaveLength(29)
    expect(monthGrid(2026, 2).filter(day => day !== null)).toHaveLength(28)
    expect(shiftMonth(2026, 12, 1)).toEqual({ year: 2027, month: 1 })
    expect(shiftMonth(2026, 1, -1)).toEqual({ year: 2025, month: 12 })
  })
})

describe('time steppers', () => {
  it('wraps hours and minutes and validates typed input', () => {
    expect(stepTimePart(23, 24, 1)).toBe(0)
    expect(stepTimePart(0, 24, -1)).toBe(23)
    expect(stepTimePart(59, 60, 1)).toBe(0)
    expect(parseTimePart('08', 23)).toBe(8)
    expect(parseTimePart('24', 23)).toBeNull()
    expect(parseTimePart('', 59)).toBeNull()
    expect(parseTimePart('7', 59)).toBe(7)
  })
})
