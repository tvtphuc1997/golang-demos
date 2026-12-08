import {
  ChangeDetectionStrategy,
  Component,
  Signal,
  ElementRef,
  computed,
  effect,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatButtonToggleModule } from '@angular/material/button-toggle';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MAT_DIALOG_DATA, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';

import { MoneyInput } from '../../../../shared/directives/money-input';
import { PHONE, mediaQuery } from '../../../../core/layout/media-query';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { FlowType } from '../../../../shared/models/flow-type';
import { parseIsoDate, toIsoDate } from '../../../../shared/utils/date';
import { currencyStep, fromMinorUnits, toMinorUnits } from '../../../../shared/utils/money';
import { Account } from '../../../accounts/account.model';
import { Category } from '../../../categories/category.model';
import { SaveTransaction, Transaction } from '../../transaction.model';

export interface TransactionFormDialogData {
  transaction?: Transaction;
  accounts: Signal<Account[]>;
  categories: Signal<Category[]>;
  currency: string;
  save: (value: SaveTransaction) => Promise<void>;
}

@Component({
  selector: 'app-transaction-form-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatButtonModule,
    MatButtonToggleModule,
    MatDatepickerModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatSelectModule,
    MoneyInput,
    TranslatePipe,
  ],
  templateUrl: './transaction-form-dialog.html',
  styleUrl: './transaction-form-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TransactionFormDialog {
  protected readonly data = inject<TransactionFormDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(MatDialogRef<TransactionFormDialog>);

  private readonly existing = this.data.transaction;
  protected readonly isEdit = !!this.existing;
  protected readonly step = currencyStep(this.data.currency);
  protected readonly saving = signal(false);
  protected readonly handset = mediaQuery(PHONE);
  private readonly amountInput = viewChild<ElementRef<HTMLInputElement>>('amountInput');

  protected readonly form = inject(NonNullableFormBuilder).group({
    type: [this.existing?.type ?? ('expense' as FlowType)],
    amount: [
      this.existing
        ? fromMinorUnits(this.existing.amount, this.data.currency)
        : (null as number | null),
      [Validators.required, Validators.min(this.step)],
    ],
    categoryId: [this.existing?.categoryId ?? '', Validators.required],
    accountId: [this.existing?.accountId ?? this.data.accounts()[0]?.id ?? '', Validators.required],
    date: [this.existing ? parseIsoDate(this.existing.date) : new Date(), Validators.required],
    note: [this.existing?.note ?? '', Validators.maxLength(255)],
  });

  private readonly type = toSignal(this.form.controls.type.valueChanges, {
    initialValue: this.form.controls.type.value,
  });

  protected readonly categories = computed(() =>
    this.data.categories().filter((c) => c.type === this.type()),
  );

  constructor() {
    effect(() => {
      const first = this.data.accounts()[0];
      if (first && !this.form.controls.accountId.value) {
        this.form.controls.accountId.setValue(first.id);
      }
    });
  }

  protected pickCategory(id: string): void {
    const control = this.form.controls.categoryId;
    control.setValue(id);
    control.markAsTouched();
    if (this.form.controls.amount.value === null) {
      this.amountInput()?.nativeElement.focus();
    }
  }

  protected changeType(type: FlowType): void {
    const selected = this.data
      .categories()
      .find((c) => c.id === this.form.controls.categoryId.value);
    if (selected && selected.type !== type) {
      this.form.controls.categoryId.setValue('');
    }
  }

  protected async submit(): Promise<void> {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const value = this.form.getRawValue();

    this.saving.set(true);
    try {
      await this.data.save({
        accountId: value.accountId,
        categoryId: value.categoryId,
        amount: toMinorUnits(value.amount ?? 0, this.data.currency),
        date: toIsoDate(value.date),
        note: value.note.trim(),
      });
      this.dialogRef.close(true);
    } catch {
    } finally {
      this.saving.set(false);
    }
  }
}
