import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../../core/http/api.service';
import { Page } from '../../core/models/api.model';
import { monthRange } from '../../shared/utils/date';
import { SaveTransaction, Transaction, TransactionFilter } from './transaction.model';

@Injectable({ providedIn: 'root' })
export class TransactionsApi {
  private readonly api = inject(ApiService);

  list(filter: TransactionFilter): Observable<Page<Transaction>> {
    const { from, to } = monthRange(filter.month);
    return this.api.getPage<Transaction>('/transactions', {
      from,
      to,
      accountId: filter.accountId,
      categoryId: filter.categoryId,
      type: filter.type,
      q: filter.q,
      page: filter.page,
      limit: filter.limit,
    });
  }

  create(body: SaveTransaction): Observable<Transaction> {
    return this.api.post<Transaction>('/transactions', body);
  }

  update(id: string, body: SaveTransaction): Observable<Transaction> {
    return this.api.put<Transaction>(`/transactions/${id}`, body);
  }

  delete(id: string): Observable<void> {
    return this.api.delete(`/transactions/${id}`);
  }
}
