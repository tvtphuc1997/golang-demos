import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import { Subscription, finalize } from 'rxjs';

import { I18nService } from '../../core/i18n/i18n.service';
import { currentMonth } from '../../shared/utils/date';
import { DashboardApi } from './dashboard.api';
import { DashboardSummary, Trend, TrendPeriod } from './dashboard.model';

@Injectable({ providedIn: 'root' })
export class DashboardStore {
  private readonly api = inject(DashboardApi);
  private readonly i18n = inject(I18nService);
  private summaryRequest?: Subscription;
  private trendRequest?: Subscription;

  private readonly _month = signal(currentMonth());
  private readonly _summary = signal<DashboardSummary | null>(null);
  private readonly _loading = signal(false);
  private readonly _period = signal<TrendPeriod>('month');
  private readonly _trend = signal<Trend | null>(null);
  private readonly _trendLoading = signal(false);
  private readonly _trendFailed = signal(false);

  readonly month = this._month.asReadonly();
  readonly summary = this._summary.asReadonly();
  readonly loading = this._loading.asReadonly();
  readonly period = this._period.asReadonly();
  readonly trend = this._trend.asReadonly();
  readonly trendLoading = this._trendLoading.asReadonly();
  readonly trendFailed = this._trendFailed.asReadonly();

  readonly savingsRate = computed(() => {
    const s = this._summary();
    return s && s.income > 0 ? Math.round((s.net / s.income) * 100) : null;
  });

  constructor() {
    let language = this.i18n.language();
    effect(() => {
      const next = this.i18n.language();
      if (next !== language) {
        language = next;
        untracked(() => this._summary() && this.load());
      }
    });
  }

  setMonth(month: string): void {
    this._month.set(month);
    this.load();
    this.loadTrend();
  }

  setPeriod(period: TrendPeriod): void {
    this._period.set(period);
    this.loadTrend();
  }

  load(): void {
    this.summaryRequest?.unsubscribe();
    this._loading.set(true);
    this.summaryRequest = this.api
      .get(this._month())
      .pipe(finalize(() => this._loading.set(false)))
      .subscribe({ next: (summary) => this._summary.set(summary), error: () => undefined });
  }

  loadTrend(): void {
    this.trendRequest?.unsubscribe();
    this._trendLoading.set(true);
    this._trendFailed.set(false);
    this.trendRequest = this.api
      .trend(this._month(), this._period())
      .pipe(finalize(() => this._trendLoading.set(false)))
      .subscribe({
        next: (trend) => this._trend.set(trend),
        error: () => {
          this._trend.set(null);
          this._trendFailed.set(true);
        },
      });
  }
}
