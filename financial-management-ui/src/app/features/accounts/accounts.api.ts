import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../../core/http/api.service';
import { Account, SaveAccount } from './account.model';

@Injectable({ providedIn: 'root' })
export class AccountsApi {
  private readonly api = inject(ApiService);

  list(): Observable<Account[]> {
    return this.api.get<Account[]>('/accounts');
  }

  create(body: SaveAccount): Observable<Account> {
    return this.api.post<Account>('/accounts', body);
  }

  update(id: string, body: SaveAccount): Observable<Account> {
    return this.api.put<Account>(`/accounts/${id}`, body);
  }

  delete(id: string): Observable<void> {
    return this.api.delete(`/accounts/${id}`);
  }
}
