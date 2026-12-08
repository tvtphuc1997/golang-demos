import { Injectable, computed, inject, signal } from '@angular/core';
import { Subscription, finalize, firstValueFrom } from 'rxjs';

import { Account, SaveAccount } from './account.model';
import { AccountsApi } from './accounts.api';

@Injectable({ providedIn: 'root' })
export class AccountsStore {
  private readonly api = inject(AccountsApi);
  private request?: Subscription;

  private readonly _items = signal<Account[]>([]);
  private readonly _loading = signal(false);

  readonly items = this._items.asReadonly();
  readonly loading = this._loading.asReadonly();
  readonly active = computed(() => this._items().filter((a) => !a.archived));
  readonly byId = computed(() => new Map(this._items().map((a) => [a.id, a])));
  readonly totalBalance = computed(() => this.active().reduce((sum, a) => sum + a.balance, 0));

  load(): void {
    this.request?.unsubscribe();
    this._loading.set(true);
    this.request = this.api
      .list()
      .pipe(finalize(() => this._loading.set(false)))
      .subscribe({ next: (items) => this._items.set(items), error: () => undefined });
  }

  async create(body: SaveAccount): Promise<void> {
    const created = await firstValueFrom(this.api.create(body));
    this._items.update((items) => [...items, created]);
  }

  async update(id: string, body: SaveAccount): Promise<void> {
    const updated = await firstValueFrom(this.api.update(id, body));
    this._items.update((items) => items.map((a) => (a.id === id ? updated : a)));
  }

  async remove(id: string): Promise<void> {
    await firstValueFrom(this.api.delete(id));
    this._items.update((items) => items.filter((a) => a.id !== id));
  }
}
