import { Injectable, computed, inject, signal } from '@angular/core';
import { Subscription, finalize, firstValueFrom } from 'rxjs';

import { currentMonth } from '../../shared/utils/date';
import { Budget, CreateBudget, UpdateBudget } from './budget.model';
import { BudgetsApi } from './budgets.api';

@Injectable({ providedIn: 'root' })
export class BudgetsStore {
  private readonly api = inject(BudgetsApi);
  private request?: Subscription;

  private readonly _month = signal(currentMonth());
  private readonly _items = signal<Budget[]>([]);
  private readonly _loading = signal(false);

  readonly month = this._month.asReadonly();
  readonly items = this._items.asReadonly();
  readonly loading = this._loading.asReadonly();
  readonly totalAmount = computed(() => this._items().reduce((sum, b) => sum + b.amount, 0));
  readonly totalSpent = computed(() => this._items().reduce((sum, b) => sum + b.spent, 0));
  readonly usedCategoryIds = computed(() => new Set(this._items().map((b) => b.categoryId)));

  setMonth(month: string): void {
    this._month.set(month);
    this.load();
  }

  load(): void {
    this.request?.unsubscribe();
    this._loading.set(true);
    this.request = this.api
      .list(this._month())
      .pipe(finalize(() => this._loading.set(false)))
      .subscribe({ next: (items) => this._items.set(items), error: () => undefined });
  }

  async create(body: CreateBudget): Promise<void> {
    const created = await firstValueFrom(this.api.create(body));
    if (created.month === this._month()) {
      this._items.update((items) => [...items, created]);
    }
  }

  async update(id: string, body: UpdateBudget): Promise<void> {
    const updated = await firstValueFrom(this.api.update(id, body));
    this._items.update((items) => items.map((b) => (b.id === id ? updated : b)));
  }

  async remove(id: string): Promise<void> {
    await firstValueFrom(this.api.delete(id));
    this._items.update((items) => items.filter((b) => b.id !== id));
  }
}
