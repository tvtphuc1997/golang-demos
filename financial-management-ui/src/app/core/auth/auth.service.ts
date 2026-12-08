import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { firstValueFrom } from 'rxjs';

import { ApiService } from '../http/api.service';
import { AuthSession, LoginRequest, RegisterRequest } from './auth.model';
import { TokenStorage } from './token.storage';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly api = inject(ApiService);
  private readonly storage = inject(TokenStorage);
  private readonly router = inject(Router);

  private readonly session = signal<AuthSession | null>(this.storage.load());

  readonly currentUser = computed(() => this.session()?.user ?? null);
  readonly isLoggedIn = computed(() => this.session() !== null);
  readonly currency = computed(() => this.currentUser()?.currency ?? 'USD');

  async login(body: LoginRequest): Promise<void> {
    const session = await firstValueFrom(this.api.post<AuthSession>('/auth/login', body));
    this.start(session);
  }

  async register(body: RegisterRequest): Promise<void> {
    const session = await firstValueFrom(this.api.post<AuthSession>('/auth/register', body));
    this.start(session);
  }

  logout(): void {
    this.storage.clear();
    this.session.set(null);
    void this.router.navigate(['/login']);
  }

  private start(session: AuthSession): void {
    this.storage.save(session);
    this.session.set(session);
  }
}
