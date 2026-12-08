import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';

import { I18nService, LANGUAGES } from '../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../core/i18n/translate.pipe';

@Component({
  selector: 'app-language-switcher',
  imports: [TranslatePipe],
  template: `
    <div
      class="track"
      role="radiogroup"
      [attr.aria-label]="'shell.language' | t"
      [style.--count]="languages.length"
      [style.--index]="selectedIndex()"
    >
      <span class="thumb" aria-hidden="true"></span>
      @for (language of languages; track language.code) {
        <button
          type="button"
          role="radio"
          class="option"
          [class.selected]="language.code === i18n.language()"
          [attr.aria-checked]="language.code === i18n.language()"
          [attr.title]="language.label"
          (click)="i18n.setLanguage(language.code)"
        >
          {{ language.code }}
        </button>
      }
    </div>
  `,
  styles: `
    .track {
      position: relative;
      display: grid;
      grid-template-columns: repeat(var(--count), 1fr);
      padding: 3px;
      border: 1px solid var(--fm-border);
      border-radius: 999px;
      background: var(--fm-card);
    }
    .thumb {
      position: absolute;
      top: 3px;
      bottom: 3px;
      left: 3px;
      width: calc((100% - 6px) / var(--count));
      border-radius: 999px;
      background: var(--fm-ink);
      box-shadow: 0 1px 3px rgb(60 42 10 / 0.25);
      transform: translateX(calc(100% * var(--index)));
      transition: transform 260ms var(--fm-ease);
    }
    .option {
      position: relative;
      min-width: 40px;
      height: 28px;
      padding: 0 10px;
      border: 0;
      border-radius: 999px;
      font: inherit;
      font-size: 0.78rem;
      font-weight: 600;
      letter-spacing: 0.06em;
      text-transform: uppercase;
      color: var(--fm-text-muted);
      background: none;
      cursor: pointer;
      transition: color 260ms var(--fm-ease);
    }
    .option:hover:not(.selected) {
      color: var(--fm-text);
    }
    .option.selected {
      color: var(--fm-brass-soft);
      cursor: default;
    }
    .option:focus-visible {
      outline: 2px solid var(--fm-brass);
      outline-offset: 1px;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class LanguageSwitcher {
  protected readonly i18n = inject(I18nService);
  protected readonly languages = LANGUAGES;
  protected readonly selectedIndex = computed(() =>
    Math.max(
      0,
      this.languages.findIndex((l) => l.code === this.i18n.language()),
    ),
  );
}
