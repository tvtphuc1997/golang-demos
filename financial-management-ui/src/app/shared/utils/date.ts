import { currentLocale } from '../../core/i18n/locale';

const pad = (value: number) => String(value).padStart(2, '0');

export function toIsoDate(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function parseIsoDate(value: string): Date {
  const [year, month, day] = value.split('-').map(Number);
  return new Date(year, month - 1, day);
}

export function todayIso(): string {
  return toIsoDate(new Date());
}

export function currentMonth(): string {
  return todayIso().slice(0, 7);
}

export function addMonths(month: string, delta: number): string {
  const [year, monthIndex] = month.split('-').map(Number);
  const date = new Date(year, monthIndex - 1 + delta, 1);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}`;
}

export function monthRange(month: string): { from: string; to: string } {
  const [year, monthIndex] = month.split('-').map(Number);
  const lastDay = new Date(year, monthIndex, 0).getDate();
  return { from: `${month}-01`, to: `${month}-${pad(lastDay)}` };
}

export function formatMonth(month: string, locale = currentLocale()): string {
  const [year, monthIndex] = month.split('-').map(Number);
  return capitalize(
    new Date(year, monthIndex - 1, 1).toLocaleDateString(locale, {
      month: 'long',
      year: 'numeric',
    }),
  );
}

export function formatDay(value: string, locale = currentLocale()): string {
  const yesterday = new Date();
  yesterday.setDate(yesterday.getDate() - 1);
  const daysAgo = value === todayIso() ? 0 : value === toIsoDate(yesterday) ? 1 : null;
  if (daysAgo !== null) {
    return capitalize(
      new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }).format(-daysAgo, 'day'),
    );
  }
  return parseIsoDate(value).toLocaleDateString(locale, {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
  });
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}
