import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  effect,
  inject,
  input,
  untracked,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatPaginatorModule, PageEvent } from '@angular/material/paginator';
import { MatSelectModule } from '@angular/material/select';
import { Router } from '@angular/router';
import { debounceTime, distinctUntilChanged } from 'rxjs';

import { AuthService } from '../../../../core/auth/auth.service';
import { I18nService } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { NotificationService } from '../../../../core/notification/notification.service';
import { Amount } from '../../../../shared/components/amount/amount';
import { confirmAction } from '../../../../shared/components/confirm-dialog/confirm-dialog';
import { EmptyState } from '../../../../shared/components/empty-state/empty-state';
import { MonthPicker } from '../../../../shared/components/month-picker/month-picker';
import { Skeleton } from '../../../../shared/components/skeleton/skeleton';
import { FlowType } from '../../../../shared/models/flow-type';
import { formatDay } from '../../../../shared/utils/date';
import { AccountsStore } from '../../../accounts/accounts.store';
import { CategoriesStore } from '../../../categories/categories.store';
import {
  TransactionFormDialog,
  TransactionFormDialogData,
} from '../../components/transaction-form-dialog/transaction-form-dialog';
import { TransactionItem } from '../../components/transaction-item/transaction-item';
import { Transaction } from '../../transaction.model';
import { TransactionsStore } from '../../transactions.store';

@Component({
  selector: 'app-transactions-page',
  imports: [
    ReactiveFormsModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatPaginatorModule,
    MatSelectModule,
    Amount,
    EmptyState,
    MonthPicker,
    Skeleton,
    TransactionItem,
    TranslatePipe,
  ],
  templateUrl: './transactions-page.html',
  styleUrl: './transactions-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TransactionsPage {
  protected readonly store = inject(TransactionsStore);
  protected readonly accounts = inject(AccountsStore);
  protected readonly categories = inject(CategoriesStore);
  private readonly auth = inject(AuthService);
  private readonly dialog = inject(MatDialog);
  private readonly notifications = inject(NotificationService);
  private readonly router = inject(Router);
  private readonly i18n = inject(I18nService);

  readonly add = input<string>();

  protected readonly formatDay = formatDay;
  protected readonly search = new FormControl(this.store.filter().q, { nonNullable: true });
  protected readonly filtersOpen = signal(false);
  protected readonly activeFilters = computed(() => {
    const f = this.store.filter();
    return [f.q, f.type, f.accountId, f.categoryId].filter(Boolean).length;
  });

  protected readonly filterCategories = computed(() => {
    const type = this.store.filter().type;
    return type ? this.categories.items().filter((c) => c.type === type) : this.categories.items();
  });

  constructor() {
    this.store.load();
    this.accounts.load();
    this.categories.load();

    this.search.valueChanges
      .pipe(debounceTime(300), distinctUntilChanged(), takeUntilDestroyed(inject(DestroyRef)))
      .subscribe((q) => this.store.setFilter({ q: q.trim() }));

    effect(() => {
      if (this.add() === '1') {
        untracked(() => {
          this.openForm();
          void this.router.navigate([], { queryParams: { add: null }, replaceUrl: true });
        });
      }
    });
  }

  protected setType(type: FlowType | ''): void {
    const category = this.categories.byId().get(this.store.filter().categoryId);
    const keepCategory = !type || category?.type === type;
    this.store.setFilter({ type, categoryId: keepCategory ? this.store.filter().categoryId : '' });
  }

  protected clearFilters(): void {
    this.search.setValue('', { emitEvent: false });
    this.store.clearFilters();
  }

  protected changePage(event: PageEvent): void {
    this.store.setPage(event.pageIndex + 1, event.pageSize);
  }

  protected openForm(transaction?: Transaction): void {
    const data: TransactionFormDialogData = {
      transaction,
      accounts: transaction ? this.accounts.items : this.accounts.active,
      categories: this.categories.items,
      currency: this.auth.currency(),
      save: async (value) => {
        if (transaction) {
          await this.store.update(transaction.id, value);
          this.notifications.success(this.i18n.t('transactions.updated'));
        } else {
          await this.store.create(value);
          this.notifications.success(this.i18n.t('transactions.added'));
        }
      },
    };
    this.dialog.open(TransactionFormDialog, {
      data,
      width: '560px',
      maxWidth: '100vw',
      panelClass: 'fm-sheet-dialog',
    });
  }

  protected async remove(transaction: Transaction): Promise<void> {
    const confirmed = await confirmAction(this.dialog, {
      title: this.i18n.t('transactions.deleteTitle'),
      message: this.i18n.t('transactions.deleteMessage'),
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(transaction.id);
      this.notifications.success(this.i18n.t('transactions.deleted'));
    } catch {}
  }
}
