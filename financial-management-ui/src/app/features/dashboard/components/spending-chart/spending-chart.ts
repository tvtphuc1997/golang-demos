import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { ChartConfiguration } from 'chart.js';
import { BaseChartDirective } from 'ng2-charts';

import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { currentLocale } from '../../../../core/i18n/locale';
import { formatMoney } from '../../../../shared/utils/money';
import { CategorySpending } from '../../dashboard.model';

@Component({
  selector: 'app-spending-chart',
  imports: [BaseChartDirective, TranslatePipe],
  template: `
    <div class="chart">
      <canvas baseChart type="doughnut" [data]="data()" [options]="options()"></canvas>
      <div class="center">
        <span class="fm-muted">{{ 'common.total' | t }}</span>
        <strong class="fm-number">{{ format(total()) }}</strong>
      </div>
    </div>
    <ul class="legend">
      @for (item of items(); track item.categoryId) {
        <li>
          <span class="dot" [style.background]="item.color"></span>
          <span class="name">{{ item.name }}</span>
          <span class="fm-number">{{ format(item.amount) }}</span>
          <span class="share fm-muted">{{ share(item.amount) }}%</span>
        </li>
      }
    </ul>
  `,
  styles: `
    :host {
      display: grid;
      grid-template-columns: minmax(180px, 220px) 1fr;
      align-items: center;
      gap: 24px;
    }
    @media (max-width: 599.98px) {
      :host {
        grid-template-columns: 1fr;
      }
    }
    .chart {
      position: relative;
      aspect-ratio: 1;
    }
    .center {
      position: absolute;
      inset: 0;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      pointer-events: none;
      font-size: 0.85rem;
    }
    .center strong {
      font-size: 1.05rem;
    }
    .legend {
      display: flex;
      flex-direction: column;
      gap: 10px;
      margin: 0;
      padding: 0;
      list-style: none;
      font-size: 0.9rem;
    }
    li {
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .dot {
      width: 10px;
      height: 10px;
      flex-shrink: 0;
      border-radius: 50%;
    }
    .name {
      flex: 1;
    }
    .share {
      width: 3.5em;
      text-align: right;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SpendingChart {
  readonly items = input.required<CategorySpending[]>();
  readonly currency = input.required<string>();

  protected readonly total = computed(() => this.items().reduce((sum, i) => sum + i.amount, 0));

  protected readonly data = computed<ChartConfiguration<'doughnut'>['data']>(() => ({
    labels: this.items().map((i) => i.name),
    datasets: [
      {
        data: this.items().map((i) => i.amount),
        backgroundColor: this.items().map((i) => i.color),
        borderWidth: 0,
        hoverOffset: 6,
      },
    ],
  }));

  protected readonly options = computed<ChartConfiguration<'doughnut'>['options']>(() => {
    const locale = currentLocale();
    return {
      cutout: '72%',
      responsive: true,
      maintainAspectRatio: true,
      animation: { animateRotate: true, duration: 700 },
      plugins: {
        tooltip: {
          callbacks: {
            label: (ctx) =>
              ` ${ctx.label}: ${formatMoney(ctx.raw as number, this.currency(), locale)}`,
          },
        },
      },
    };
  });

  protected format(amount: number): string {
    return formatMoney(amount, this.currency());
  }

  protected share(amount: number): number {
    const total = this.total();
    return total > 0 ? Math.round((amount / total) * 100) : 0;
  }
}
