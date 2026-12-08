import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';

import { AuthService } from '../../../../core/auth/auth.service';
import { I18nService } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { NotificationService } from '../../../../core/notification/notification.service';
import { confirmAction } from '../../../../shared/components/confirm-dialog/confirm-dialog';
import { EmptyState } from '../../../../shared/components/empty-state/empty-state';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { MonthPicker } from '../../../../shared/components/month-picker/month-picker';
import { Skeleton } from '../../../../shared/components/skeleton/skeleton';
import { MoneyPipe } from '../../../../shared/pipes/money.pipe';
import { CategoriesStore } from '../../../categories/categories.store';
import { Budget, budgetPercent, budgetStatus } from '../../budget.model';
import { BudgetsStore } from '../../budgets.store';
import {
  BudgetFormDialog,
  BudgetFormDialogData,
} from '../../components/budget-form-dialog/budget-form-dialog';
import { ProgressBar } from '../../../../shared/components/progress-bar/progress-bar';

@Component({
  selector: 'app-budgets-page',
  imports: [
    MatButtonModule,
    MatIconModule,
    MatMenuModule,
    ProgressBar,
    EmptyState,
    IconBubble,
    MonthPicker,
    Skeleton,
    MoneyPipe,
    TranslatePipe,
  ],
  templateUrl: './budgets-page.html',
  styleUrl: './budgets-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BudgetsPage {
  protected readonly store = inject(BudgetsStore);
  protected readonly categories = inject(CategoriesStore);
  private readonly auth = inject(AuthService);
  private readonly dialog = inject(MatDialog);
  private readonly notifications = inject(NotificationService);
  private readonly i18n = inject(I18nService);

  protected readonly percent = budgetPercent;
  protected readonly status = budgetStatus;
  protected readonly overall = computed(() => ({
    amount: this.store.totalAmount(),
    spent: this.store.totalSpent(),
  }));

  constructor() {
    this.store.load();
    this.categories.load();
  }

  protected openForm(budget?: Budget): void {
    const month = this.store.month();
    const used = this.store.usedCategoryIds();
    const data: BudgetFormDialogData = {
      budget,
      month,
      categories: this.categories.expense().filter((c) => !used.has(c.id)),
      categoryName: budget ? this.categories.byId().get(budget.categoryId)?.name : undefined,
      currency: this.auth.currency(),
      save: async (value) => {
        if (budget) {
          await this.store.update(budget.id, { amount: value.amount });
          this.notifications.success(this.i18n.t('budgets.updated'));
        } else {
          await this.store.create({ ...value, month });
          this.notifications.success(this.i18n.t('budgets.created'));
        }
      },
    };
    this.dialog.open(BudgetFormDialog, { data, width: '460px' });
  }

  protected async remove(budget: Budget): Promise<void> {
    const name =
      this.categories.byId().get(budget.categoryId)?.name ?? this.i18n.t('budgets.thisCategory');
    const confirmed = await confirmAction(this.dialog, {
      title: this.i18n.t('budgets.deleteTitle'),
      message: this.i18n.t('budgets.deleteMessage', { name }),
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(budget.id);
      this.notifications.success(this.i18n.t('budgets.deleted'));
    } catch {}
  }
}
