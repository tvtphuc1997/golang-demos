import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import { Subscription, finalize, firstValueFrom } from 'rxjs';

import { I18nService } from '../../core/i18n/i18n.service';
import { CategoriesApi } from './categories.api';
import { Category, CreateCategory, UpdateCategory } from './category.model';

const byName = (a: Category, b: Category) => a.name.localeCompare(b.name);

@Injectable({ providedIn: 'root' })
export class CategoriesStore {
  private readonly api = inject(CategoriesApi);
  private readonly i18n = inject(I18nService);
  private request?: Subscription;

  private readonly _items = signal<Category[]>([]);
  private readonly _loading = signal(false);

  readonly items = this._items.asReadonly();
  readonly loading = this._loading.asReadonly();
  readonly expense = computed(() => this._items().filter((c) => c.type === 'expense'));
  readonly income = computed(() => this._items().filter((c) => c.type === 'income'));
  readonly byId = computed(() => new Map(this._items().map((c) => [c.id, c])));

  constructor() {
    let language = this.i18n.language();
    effect(() => {
      const next = this.i18n.language();
      if (next !== language) {
        language = next;
        untracked(() => this._items().length > 0 && this.load());
      }
    });
  }

  load(): void {
    this.request?.unsubscribe();
    this._loading.set(true);
    this.request = this.api
      .list()
      .pipe(finalize(() => this._loading.set(false)))
      .subscribe({
        next: (items) => this._items.set([...items].sort(byName)),
        error: () => undefined,
      });
  }

  async create(body: CreateCategory): Promise<void> {
    const created = await firstValueFrom(this.api.create(body));
    this._items.update((items) => [...items, created].sort(byName));
  }

  async update(id: string, body: UpdateCategory): Promise<void> {
    const updated = await firstValueFrom(this.api.update(id, body));
    this._items.update((items) => items.map((c) => (c.id === id ? updated : c)).sort(byName));
  }

  async remove(id: string): Promise<void> {
    await firstValueFrom(this.api.delete(id));
    this._items.update((items) => items.filter((c) => c.id !== id));
  }
}
