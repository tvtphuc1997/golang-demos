import { signal } from '@angular/core';

const locale = signal('en-US');

export const currentLocale = locale.asReadonly();

export function setCurrentLocale(value: string): void {
  locale.set(value);
}
