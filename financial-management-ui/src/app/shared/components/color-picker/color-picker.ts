import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { TranslatePipe } from '../../../core/i18n/translate.pipe';
import { COLORS } from '../../constants/options';

@Component({
  selector: 'app-color-picker',
  imports: [MatIconModule, TranslatePipe],
  template: `
    @for (color of colors; track color) {
      <button
        type="button"
        class="swatch"
        [style.--swatch]="color"
        [class.selected]="color === value()"
        [attr.aria-label]="'common.colorOption' | t: { color }"
        [attr.aria-pressed]="color === value()"
        (click)="valueChange.emit(color)"
      >
        @if (color === value()) {
          <mat-icon>check</mat-icon>
        }
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
      padding: 5px;
    }
    .swatch {
      display: grid;
      place-items: center;
      width: 32px;
      height: 32px;
      padding: 0;
      border: 0;
      border-radius: 50%;
      color: #fff;
      background: var(--swatch);
      cursor: pointer;
      transition: box-shadow var(--fm-transition);
    }
    .swatch:hover {
      box-shadow:
        0 0 0 2px var(--mat-sys-surface-container-high),
        0 0 0 4px color-mix(in srgb, var(--swatch) 45%, transparent);
    }
    .swatch.selected {
      box-shadow:
        0 0 0 2px var(--mat-sys-surface-container-high),
        0 0 0 4px var(--swatch);
    }
    .swatch:focus-visible {
      outline: 2px solid var(--mat-sys-primary);
      outline-offset: 4px;
    }
    mat-icon {
      font-size: 18px;
      width: 18px;
      height: 18px;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ColorPicker {
  readonly value = input<string>('');
  readonly valueChange = output<string>();

  protected readonly colors = COLORS;
}
