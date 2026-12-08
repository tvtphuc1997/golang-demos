import { Pipe, PipeTransform, inject } from '@angular/core';

import { AuthService } from '../../core/auth/auth.service';
import { formatMoney } from '../utils/money';

@Pipe({ name: 'money', pure: false })
export class MoneyPipe implements PipeTransform {
  private readonly auth = inject(AuthService);

  transform(minorUnits: number | null | undefined, currency?: string): string {
    return formatMoney(minorUnits ?? 0, currency ?? this.auth.currency());
  }
}
