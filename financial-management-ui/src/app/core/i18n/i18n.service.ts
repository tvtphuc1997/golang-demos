import { DOCUMENT, Injectable, computed, effect, inject, signal } from '@angular/core';
import { DateAdapter } from '@angular/material/core';

import { setCurrentLocale } from './locale';
import { TranslationKey, en } from './translations/en';
import { vi } from './translations/vi';

export type Language = 'en' | 'vi';

export const LANGUAGES: { code: Language; label: string; locale: string }[] = [
  { code: 'en', label: 'English', locale: 'en-US' },
  { code: 'vi', label: 'Tiếng Việt', locale: 'vi-VN' },
];

export type TranslationParams = Record<string, string | number>;

const STORAGE_KEY = 'fm.lang';
const DICTIONARIES: Record<Language, Map<string, string>> = {
  en: flatten(en),
  vi: flatten(vi),
};

@Injectable({ providedIn: 'root' })
export class I18nService {
  private readonly document = inject(DOCUMENT);
  private readonly dateAdapter = inject(DateAdapter, { optional: true });

  private readonly _language = signal<Language>(initialLanguage());
  readonly language = this._language.asReadonly();
  readonly locale = computed(() => LANGUAGES.find((l) => l.code === this._language())!.locale);

  constructor() {
    setCurrentLocale(this.locale());
    effect(() => {
      const language = this._language();
      const locale = this.locale();
      localStorage.setItem(STORAGE_KEY, language);
      this.document.documentElement.lang = language;
      setCurrentLocale(locale);
      this.dateAdapter?.setLocale(locale);
    });
  }

  setLanguage(language: Language): void {
    this._language.set(language);
  }

  t(key: TranslationKey, params?: TranslationParams): string {
    const text = DICTIONARIES[this._language()].get(key) ?? DICTIONARIES.en.get(key) ?? key;
    if (!params) {
      return text;
    }
    return text.replace(/\{(\w+)\}/g, (match, name: string) =>
      name in params ? String(params[name]) : match,
    );
  }
}

function initialLanguage(): Language {
  const saved = localStorage.getItem(STORAGE_KEY);
  if (saved === 'en' || saved === 'vi') {
    return saved;
  }
  return navigator.language?.toLowerCase().startsWith('vi') ? 'vi' : 'en';
}

interface TextTree {
  [key: string]: string | TextTree;
}

function flatten(
  tree: TextTree,
  prefix = '',
  out = new Map<string, string>(),
): Map<string, string> {
  for (const [key, value] of Object.entries(tree)) {
    if (typeof value === 'string') {
      out.set(prefix + key, value);
    } else {
      flatten(value, `${prefix}${key}.`, out);
    }
  }
  return out;
}
