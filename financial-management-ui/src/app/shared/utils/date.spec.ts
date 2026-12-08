import {
  addMonths,
  formatDay,
  formatMonth,
  monthRange,
  parseIsoDate,
  toIsoDate,
  todayIso,
} from './date';

describe('date utils', () => {
  it('moves between months across a year boundary', () => {
    expect(addMonths('2026-12', 1)).toBe('2027-01');
    expect(addMonths('2026-01', -1)).toBe('2025-12');
  });

  it('returns the first and last day of a month', () => {
    expect(monthRange('2026-02')).toEqual({ from: '2026-02-01', to: '2026-02-28' });
    expect(monthRange('2028-02')).toEqual({ from: '2028-02-01', to: '2028-02-29' });
  });

  it('names months and days in the given language', () => {
    expect(formatMonth('2026-12', 'en-US')).toBe('December 2026');
    expect(formatMonth('2026-12', 'vi-VN')).toBe('Tháng 12 năm 2026');
    expect(formatDay(todayIso(), 'en-US')).toBe('Today');
    expect(formatDay(todayIso(), 'vi-VN')).toBe('Hôm nay');
  });

  it('round-trips ISO dates', () => {
    expect(toIsoDate(parseIsoDate('2026-12-08'))).toBe('2026-12-08');
  });
});
