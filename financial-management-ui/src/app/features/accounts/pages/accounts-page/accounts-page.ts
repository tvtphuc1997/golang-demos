import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import { AuthService } from '../../../../core/auth/auth.service';
import { I18nService } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { NotificationService } from '../../../../core/notification/notification.service';
import { confirmAction } from '../../../../shared/components/confirm-dialog/confirm-dialog';
import { EmptyState } from '../../../../shared/components/empty-state/empty-state';
import { Skeleton } from '../../../../shared/components/skeleton/skeleton';
import { MoneyPipe } from '../../../../shared/pipes/money.pipe';
import { Account } from '../../account.model';
import { AccountsStore } from '../../accounts.store';
import { AccountCard } from '../../components/account-card/account-card';
import {
  AccountFormDialog,
  AccountFormDialogData,
} from '../../components/account-form-dialog/account-form-dialog';

@Component({
  selector: 'app-accounts-page',
  imports: [
    MatButtonModule,
    MatIconModule,
    AccountCard,
    EmptyState,
    Skeleton,
    MoneyPipe,
    TranslatePipe,
  ],
  templateUrl: './accounts-page.html',
  styleUrl: './accounts-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AccountsPage {
  protected readonly store = inject(AccountsStore);
  private readonly auth = inject(AuthService);
  private readonly dialog = inject(MatDialog);
  private readonly notifications = inject(NotificationService);
  private readonly i18n = inject(I18nService);

  constructor() {
    this.store.load();
  }

  protected openForm(account?: Account): void {
    const data: AccountFormDialogData = {
      account,
      currency: this.auth.currency(),
      save: async (value) => {
        if (account) {
          await this.store.update(account.id, value);
          this.notifications.success(this.i18n.t('accounts.updated'));
        } else {
          await this.store.create(value);
          this.notifications.success(this.i18n.t('accounts.created'));
        }
      },
    };
    this.dialog.open(AccountFormDialog, { data, width: '520px' });
  }

  protected async remove(account: Account): Promise<void> {
    const confirmed = await confirmAction(this.dialog, {
      title: this.i18n.t('accounts.deleteTitle'),
      message: this.i18n.t('accounts.deleteMessage', { name: account.name }),
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(account.id);
      this.notifications.success(this.i18n.t('accounts.deleted'));
    } catch {}
  }
}
