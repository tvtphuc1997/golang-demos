import { HttpErrorResponse } from '@angular/common/http';

import { I18nService } from '../i18n/i18n.service';
import { ApiErrorBody } from '../models/api.model';

export function apiErrorMessage(error: unknown, i18n: I18nService): string {
  if (!(error instanceof HttpErrorResponse)) {
    return i18n.t('errors.generic');
  }
  if (error.status === 0) {
    return i18n.t('errors.offline');
  }
  const body = error.error as Partial<ApiErrorBody> | null;
  return body?.error?.message ?? i18n.t('errors.requestFailed', { status: error.status });
}
