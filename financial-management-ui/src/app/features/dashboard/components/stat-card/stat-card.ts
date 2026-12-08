import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { MoneyPipe } from '../../../../shared/pipes/money.pipe';

export type StatTone = 'primary' | 'income' | 'expense' | 'neutral';

@Component({
  selector: 'app-stat-card',
  imports: [MatIconModule, MoneyPipe],
  template: `
    <div class="top">
      <span class="label fm-eyebrow">{{ label() }}</span>
      <span class="icon"
        ><mat-icon>{{ icon() }}</mat-icon></span
      >
    </div>
    <strong class="value fm-figure">{{ value() | money }}</strong>
    @if (hint()) {
      <span class="hint">{{ hint() }}</span>
    }
  `,
  host: {
    class: 'fm-card fm-card--hover',
    '[class]': 'tone()',
    '[class.fm-ink-panel]': "tone() === 'primary'",
  },
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 20px 22px;
      overflow: hidden;
      --tone: var(--fm-text-muted);
    }
    :host::before {
      content: '';
      position: absolute;
      inset: 0 0 auto;
      height: 3px;
      background: var(--tone);
      opacity: 0.85;
    }
    :host(.income) {
      --tone: var(--fm-income);
    }
    :host(.expense) {
      --tone: var(--fm-expense);
    }
    :host(.neutral) {
      --tone: var(--fm-brass);
    }
    :host(.primary) {
      --tone: var(--fm-brass-soft);
    }
    .top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
    }
    .label {
      color: var(--fm-text-muted);
    }
    :host(.primary) .label {
      color: var(--fm-ink-muted);
    }
    .icon {
      display: grid;
      place-items: center;
      width: 32px;
      height: 32px;
      border-radius: 50%;
      color: var(--tone);
      background: color-mix(in srgb, var(--tone) 12%, transparent);
    }
    .icon mat-icon {
      font-size: 18px;
      width: 18px;
      height: 18px;
    }
    .value {
      font-size: 1.85rem;
      line-height: 1.1;
    }
    .hint {
      font-size: 0.8rem;
      color: var(--fm-text-muted);
    }
    :host(.primary) .hint {
      color: var(--fm-ink-muted);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class StatCard {
  readonly label = input.required<string>();
  readonly icon = input.required<string>();
  readonly value = input.required<number>();
  readonly tone = input<StatTone>('neutral');
  readonly hint = input('');
}
