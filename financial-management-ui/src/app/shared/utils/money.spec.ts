import { currencyDigits, currencyName, formatMoney, fromMinorUnits, toMinorUnits } from './money';

describe('money utils', () => {
  it('knows the decimal places of a currency', () => {
    expect(currencyDigits('USD')).toBe(2);
    expect(currencyDigits('VND')).toBe(0);
    expect(currencyDigits('JPY')).toBe(0);
  });

  it('converts to minor units without float errors', () => {
    expect(toMinorUnits(12.34, 'USD')).toBe(1234);
    expect(toMinorUnits(0.1 + 0.2, 'USD')).toBe(30);
    expect(toMinorUnits(50000, 'VND')).toBe(50000);
  });

  it('formats amounts in the given language', () => {
    expect(formatMoney(5000000, 'VND', 'en-US')).toBe('₫5,000,000');
    expect(formatMoney(5000000, 'VND', 'vi-VN')).toBe('5.000.000 ₫');
    expect(currencyName('VND', 'vi-VN')).toBe('Đồng Việt Nam');
  });

  it('converts back from minor units', () => {
    expect(fromMinorUnits(1234, 'USD')).toBe(12.34);
    expect(fromMinorUnits(50000, 'VND')).toBe(50000);
  });
});
