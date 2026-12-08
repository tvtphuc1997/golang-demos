import { Injectable, effect, inject } from '@angular/core';
import { Title } from '@angular/platform-browser';
import { RouterStateSnapshot, TitleStrategy } from '@angular/router';

import { I18nService } from './i18n.service';
import { TranslationKey } from './translations/en';

@Injectable()
export class I18nTitleStrategy extends TitleStrategy {
  private readonly title = inject(Title);
  private readonly i18n = inject(I18nService);
  private snapshot?: RouterStateSnapshot;

  constructor() {
    super();
    effect(() => {
      this.i18n.language();
      if (this.snapshot) {
        this.apply(this.snapshot);
      }
    });
  }

  override updateTitle(snapshot: RouterStateSnapshot): void {
    this.snapshot = snapshot;
    this.apply(snapshot);
  }

  private apply(snapshot: RouterStateSnapshot): void {
    const app = this.i18n.t('app.name');
    const key = this.buildTitle(snapshot) as TranslationKey | undefined;
    this.title.setTitle(key ? `${this.i18n.t(key)} · ${app}` : app);
  }
}
