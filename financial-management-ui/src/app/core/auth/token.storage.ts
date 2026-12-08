import { Injectable } from '@angular/core';

import { AuthSession } from './auth.model';

const STORAGE_KEY = 'fm.session';

@Injectable({ providedIn: 'root' })
export class TokenStorage {
  save(session: AuthSession): void {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
  }

  load(): AuthSession | null {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return null;
    }
    try {
      const session = JSON.parse(raw) as AuthSession;
      if (new Date(session.expiresAt).getTime() <= Date.now()) {
        this.clear();
        return null;
      }
      return session;
    } catch {
      this.clear();
      return null;
    }
  }

  token(): string | null {
    return this.load()?.token ?? null;
  }

  clear(): void {
    localStorage.removeItem(STORAGE_KEY);
  }
}
