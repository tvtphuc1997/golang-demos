import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../../core/http/api.service';
import { Category, CreateCategory, UpdateCategory } from './category.model';

@Injectable({ providedIn: 'root' })
export class CategoriesApi {
  private readonly api = inject(ApiService);

  list(): Observable<Category[]> {
    return this.api.get<Category[]>('/categories');
  }

  create(body: CreateCategory): Observable<Category> {
    return this.api.post<Category>('/categories', body);
  }

  update(id: string, body: UpdateCategory): Observable<Category> {
    return this.api.put<Category>(`/categories/${id}`, body);
  }

  delete(id: string): Observable<void> {
    return this.api.delete(`/categories/${id}`);
  }
}
