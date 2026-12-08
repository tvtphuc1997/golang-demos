import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import { MoneyPipe } from '../../pipes/money.pipe';

@Component({
  selector: 'app-amount',
  imports: [MoneyPipe],
  template: `<span class="fm-number" [class]="tone()">{{ sign() }}{{ value() | money }}</span>`,
  styles: `
    :host {
      font-weight: 600;
      white-space: nowrap;
    }
    .income {
      color: var(--fm-income);
    }
    .expense {
      color: var(--fm-expense);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Amount {
  readonly value = input.required<number>();
  readonly type = input<'income' | 'expense' | 'neutral'>('neutral');

  protected readonly tone = computed(() => this.type());
  protected readonly sign = computed(() => {
    switch (this.type()) {
      case 'income':
        return '+';
      case 'expense':
        return '−';
      default:
        return '';
    }
  });
}
