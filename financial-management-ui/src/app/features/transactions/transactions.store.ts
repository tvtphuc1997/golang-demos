import { Injectable, computed, inject, signal } from '@angular/core';
import { Subscription, finalize, firstValueFrom } from 'rxjs';

import { currentMonth } from '../../shared/utils/date';
import { SaveTransaction, Transaction, TransactionFilter, groupByDay } from './transaction.model';
import { TransactionsApi } from './transactions.api';

const DEFAULT_FILTER: TransactionFilter = {
  month: currentMonth(),
  accountId: '',
  categoryId: '',
  type: '',
  q: '',
  page: 1,
  limit: 50,
};

@Injectable({ providedIn: 'root' })
export class TransactionsStore {
  private readonly api = inject(TransactionsApi);
  private request?: Subscription;

  private readonly _filter = signal<TransactionFilter>(DEFAULT_FILTER);
  private readonly _items = signal<Transaction[]>([]);
  private readonly _total = signal(0);
  private readonly _loading = signal(false);

  readonly filter = this._filter.asReadonly();
  readonly items = this._items.asReadonly();
  readonly total = this._total.asReadonly();
  readonly loading = this._loading.asReadonly();

  readonly days = computed(() => groupByDay(this._items()));
  readonly pageIncome = computed(() => this.sum('income'));
  readonly pageExpense = computed(() => this.sum('expense'));
  readonly hasFilters = computed(() => {
    const f = this._filter();
    return !!(f.accountId || f.categoryId || f.type || f.q);
  });

  setFilter(changes: Partial<Omit<TransactionFilter, 'page'>>): void {
    this._filter.update((f) => ({ ...f, ...changes, page: 1 }));
    this.load();
  }

  setPage(page: number, limit: number): void {
    this._filter.update((f) => ({ ...f, page, limit }));
    this.load();
  }

  clearFilters(): void {
    this.setFilter({ accountId: '', categoryId: '', type: '', q: '' });
  }

  load(): void {
    this.request?.unsubscribe();
    this._loading.set(true);
    this.request = this.api
      .list(this._filter())
      .pipe(finalize(() => this._loading.set(false)))
      .subscribe({
        next: (page) => {
          this._items.set(page.items);
          this._total.set(page.meta.total);
        },
        error: () => undefined,
      });
  }

  async create(body: SaveTransaction): Promise<void> {
    await firstValueFrom(this.api.create(body));
    this.load();
  }

  async update(id: string, body: SaveTransaction): Promise<void> {
    await firstValueFrom(this.api.update(id, body));
    this.load();
  }

  async remove(id: string): Promise<void> {
    await firstValueFrom(this.api.delete(id));
    this.load();
  }

  private sum(type: Transaction['type']): number {
    return this._items()
      .filter((t) => t.type === type)
      .reduce((total, t) => total + t.amount, 0);
  }
}
