import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { ChartConfiguration } from 'chart.js';
import { BaseChartDirective } from 'ng2-charts';

import { I18nService } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { parseIsoDate } from '../../../../shared/utils/date';
import { formatMoney, formatMoneyCompact } from '../../../../shared/utils/money';
import { TrendPeriod, TrendPoint } from '../../dashboard.model';

const PALETTE = {
  light: {
    income: '47, 122, 76',
    expense: '176, 58, 46',
    text: '#746e63',
    grid: 'rgba(60, 42, 10, 0.07)',
  },
  dark: {
    income: '116, 198, 157',
    expense: '239, 143, 127',
    text: '#9a958b',
    grid: 'rgba(255, 255, 255, 0.06)',
  },
};

function bucketLabel(start: string, period: TrendPeriod, locale: string): string {
  const date = parseIsoDate(start);
  const numeric = locale.startsWith('vi');
  switch (period) {
    case 'week':
      return date.toLocaleDateString(locale, {
        month: numeric ? 'numeric' : 'short',
        day: 'numeric',
      });
    case 'year':
      return String(date.getFullYear());
    default:
      return date.toLocaleDateString(locale, {
        month: numeric ? 'numeric' : 'short',
        year: '2-digit',
      });
  }
}

@Component({
  selector: 'app-trend-chart',
  imports: [BaseChartDirective, TranslatePipe],
  template: `
    <div class="legend">
      <span class="item">
        <span class="dot income"></span>{{ 'common.income' | t }}
        <strong class="fm-number">{{ format(totals().income) }}</strong>
      </span>
      <span class="item">
        <span class="dot expense"></span>{{ 'common.expenses' | t }}
        <strong class="fm-number">{{ format(totals().expense) }}</strong>
      </span>
    </div>
    <div class="chart">
      <canvas baseChart type="line" [data]="data()" [options]="options()"></canvas>
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: 12px;
    }
    .legend {
      display: flex;
      flex-wrap: wrap;
      gap: 20px;
      font-size: 0.85rem;
      color: var(--fm-text-muted);
    }
    .item {
      display: inline-flex;
      align-items: center;
      gap: 8px;
    }
    .item strong {
      color: var(--fm-text);
    }
    .dot {
      width: 10px;
      height: 10px;
      border-radius: 50%;
    }
    .dot.income {
      background: var(--fm-income);
    }
    .dot.expense {
      background: var(--fm-expense);
    }
    .chart {
      position: relative;
      height: 280px;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TrendChart {
  readonly points = input.required<TrendPoint[]>();
  readonly period = input.required<TrendPeriod>();
  readonly currency = input.required<string>();
  readonly dark = input(false);

  private readonly i18n = inject(I18nService);

  private readonly palette = computed(() => (this.dark() ? PALETTE.dark : PALETTE.light));

  protected readonly totals = computed(() =>
    this.points().reduce(
      (sum, p) => ({ income: sum.income + p.income, expense: sum.expense + p.expense }),
      { income: 0, expense: 0 },
    ),
  );

  protected readonly data = computed<ChartConfiguration<'line'>['data']>(() => {
    const colors = this.palette();
    const line = (label: string, values: number[], rgb: string) => ({
      label,
      data: values,
      borderColor: `rgb(${rgb})`,
      pointBackgroundColor: `rgb(${rgb})`,
      tension: 0.35,
      borderWidth: 2.5,
      pointRadius: 3,
      pointHoverRadius: 6,
    });

    return {
      labels: this.points().map((p) => bucketLabel(p.start, this.period(), this.i18n.locale())),
      datasets: [
        {
          ...line(
            this.i18n.t('common.income'),
            this.points().map((p) => p.income),
            colors.income,
          ),
          fill: {
            target: '+1',
            above: `rgba(${colors.income}, 0.14)`,
            below: `rgba(${colors.expense}, 0.14)`,
          },
        },
        {
          ...line(
            this.i18n.t('common.expenses'),
            this.points().map((p) => p.expense),
            colors.expense,
          ),
          fill: false,
        },
      ],
    };
  });

  protected readonly options = computed<ChartConfiguration<'line'>['options']>(() => {
    const colors = this.palette();
    const locale = this.i18n.locale();
    return {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: 'index', intersect: false },
      animation: { duration: 600 },
      plugins: {
        legend: { display: false },
        tooltip: {
          padding: 12,
          boxPadding: 6,
          callbacks: { label: (ctx) => ` ${ctx.dataset.label}: ${this.format(ctx.parsed.y ?? 0)}` },
        },
      },
      scales: {
        x: {
          grid: { display: false },
          border: { display: false },
          ticks: { color: colors.text },
        },
        y: {
          beginAtZero: true,
          grid: { color: colors.grid },
          border: { display: false },
          ticks: {
            color: colors.text,
            maxTicksLimit: 5,
            callback: (value) => formatMoneyCompact(Number(value), this.currency(), locale),
          },
        },
      },
    };
  });

  protected format(amount: number): string {
    return formatMoney(amount, this.currency());
  }
}
