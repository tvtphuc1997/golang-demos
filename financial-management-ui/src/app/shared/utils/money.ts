import { currentLocale } from '../../core/i18n/locale';

const digitsCache = new Map<string, number>();

export function currencyDigits(currency: string): number {
  const cached = digitsCache.get(currency);
  if (cached !== undefined) {
    return cached;
  }
  let digits = 2;
  try {
    digits =
      new Intl.NumberFormat('en', { style: 'currency', currency }).resolvedOptions()
        .maximumFractionDigits ?? 2;
  } catch {}
  digitsCache.set(currency, digits);
  return digits;
}

export function toMinorUnits(amount: number, currency: string): number {
  return Math.round(amount * 10 ** currencyDigits(currency));
}

export function fromMinorUnits(minor: number, currency: string): number {
  return minor / 10 ** currencyDigits(currency);
}

export function formatMoney(minor: number, currency: string, locale = currentLocale()): string {
  try {
    return new Intl.NumberFormat(locale, { style: 'currency', currency }).format(
      fromMinorUnits(minor, currency),
    );
  } catch {
    return `${fromMinorUnits(minor, currency)} ${currency}`;
  }
}

const CURRENCY_LOCALES: Record<string, string> = {
  VND: 'vi-VN',
  USD: 'en-US',
  EUR: 'de-DE',
  GBP: 'en-GB',
  JPY: 'ja-JP',
  KRW: 'ko-KR',
  SGD: 'en-SG',
  AUD: 'en-AU',
  THB: 'th-TH',
};

export function currencyLocale(currency: string): string {
  return CURRENCY_LOCALES[currency] ?? 'en-US';
}

export function numberSeparators(currency: string): { group: string; decimal: string } {
  const parts = new Intl.NumberFormat(currencyLocale(currency)).formatToParts(1234567.5);
  return {
    group: parts.find((p) => p.type === 'group')?.value ?? ',',
    decimal: parts.find((p) => p.type === 'decimal')?.value ?? '.',
  };
}

export function currencyStep(currency: string): number {
  return 1 / 10 ** currencyDigits(currency);
}

export function formatMoneyCompact(
  minor: number,
  currency: string,
  locale = currentLocale(),
): string {
  try {
    return new Intl.NumberFormat(locale, {
      style: 'currency',
      currency,
      notation: 'compact',
      maximumFractionDigits: 1,
    }).format(fromMinorUnits(minor, currency));
  } catch {
    return formatMoney(minor, currency, locale);
  }
}

export function currencyName(code: string, locale = currentLocale()): string {
  try {
    return new Intl.DisplayNames([locale], { type: 'currency' }).of(code) ?? code;
  } catch {
    return code;
  }
}
