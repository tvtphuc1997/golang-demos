import { TestBed } from '@angular/core/testing';
import { provideNativeDateAdapter } from '@angular/material/core';

import { I18nService } from './i18n.service';
import { currentLocale } from './locale';

describe('I18nService', () => {
  let i18n: I18nService;

  beforeEach(() => {
    localStorage.setItem('fm.lang', 'en');
    TestBed.configureTestingModule({ providers: [provideNativeDateAdapter()] });
    i18n = TestBed.inject(I18nService);
  });

  it('translates keys and fills placeholders', () => {
    expect(i18n.t('nav.dashboard')).toBe('Dashboard');
    expect(i18n.t('budgets.used', { percent: 80 })).toBe('80% used');
  });

  it('switches language and locale', () => {
    i18n.setLanguage('vi');
    TestBed.tick();
    expect(i18n.t('nav.dashboard')).toBe('Tổng quan');
    expect(i18n.t('budgets.used', { percent: 80 })).toBe('Đã dùng 80%');
    expect(currentLocale()).toBe('vi-VN');
    expect(localStorage.getItem('fm.lang')).toBe('vi');
    expect(document.documentElement.lang).toBe('vi');
  });
});
