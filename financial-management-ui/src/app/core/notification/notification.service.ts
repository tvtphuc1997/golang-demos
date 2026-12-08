import { Injectable, inject } from '@angular/core';
import { MatSnackBar } from '@angular/material/snack-bar';

import { I18nService } from '../i18n/i18n.service';

@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly snackBar = inject(MatSnackBar);
  private readonly i18n = inject(I18nService);

  success(message: string): void {
    this.snackBar.open(message, undefined, { duration: 2500, panelClass: 'fm-snack-success' });
  }

  error(message: string): void {
    this.snackBar.open(message, this.i18n.t('common.close'), { duration: 5000, panelClass: 'fm-snack-error' });
  }
}
