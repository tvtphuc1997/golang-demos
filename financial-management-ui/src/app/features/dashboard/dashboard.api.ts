import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../../core/http/api.service';
import { DashboardSummary, Trend, TrendPeriod } from './dashboard.model';

@Injectable({ providedIn: 'root' })
export class DashboardApi {
  private readonly api = inject(ApiService);

  get(month: string): Observable<DashboardSummary> {
    return this.api.get<DashboardSummary>('/dashboard', { month });
  }

  trend(month: string, period: TrendPeriod): Observable<Trend> {
    return this.api.get<Trend>('/dashboard/trend', { month, period });
  }
}
