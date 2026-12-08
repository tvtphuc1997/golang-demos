import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';

import { AuthService } from '../auth/auth.service';
import { I18nService } from '../i18n/i18n.service';
import { NotificationService } from '../notification/notification.service';
import { apiErrorMessage } from './api-error';

export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const notifications = inject(NotificationService);
  const auth = inject(AuthService);
  const i18n = inject(I18nService);

  return next(req).pipe(
    catchError((error: unknown) => {
      if (error instanceof HttpErrorResponse && error.status === 401 && auth.isLoggedIn()) {
        auth.logout();
        notifications.error(i18n.t('errors.sessionExpired'));
      } else {
        notifications.error(apiErrorMessage(error, i18n));
      }
      return throwError(() => error);
    }),
  );
};
