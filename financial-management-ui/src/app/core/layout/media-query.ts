import { BreakpointObserver } from '@angular/cdk/layout';
import { Signal, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { map } from 'rxjs';

export const PHONE = '(max-width: 599.98px)';
export const COMPACT = '(max-width: 960px)';

export function mediaQuery(query: string): Signal<boolean> {
  return toSignal(
    inject(BreakpointObserver)
      .observe(query)
      .pipe(map((state) => state.matches)),
    { initialValue: typeof window !== 'undefined' && window.matchMedia(query).matches },
  );
}
