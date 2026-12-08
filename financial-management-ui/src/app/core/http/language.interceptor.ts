import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';

import { environment } from '../../../environments/environment';
import { I18nService } from '../i18n/i18n.service';

export const languageInterceptor: HttpInterceptorFn = (req, next) => {
  if (!req.url.startsWith(environment.apiUrl)) {
    return next(req);
  }
  const language = inject(I18nService).language();
  return next(req.clone({ setHeaders: { 'Accept-Language': language } }));
};
