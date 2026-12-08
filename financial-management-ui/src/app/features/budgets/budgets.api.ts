import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../../core/http/api.service';
import { Budget, CreateBudget, UpdateBudget } from './budget.model';

@Injectable({ providedIn: 'root' })
export class BudgetsApi {
  private readonly api = inject(ApiService);

  list(month: string): Observable<Budget[]> {
    return this.api.get<Budget[]>('/budgets', { month });
  }

  create(body: CreateBudget): Observable<Budget> {
    return this.api.post<Budget>('/budgets', body);
  }

  update(id: string, body: UpdateBudget): Observable<Budget> {
    return this.api.put<Budget>(`/budgets/${id}`, body);
  }

  delete(id: string): Observable<void> {
    return this.api.delete(`/budgets/${id}`);
  }
}
