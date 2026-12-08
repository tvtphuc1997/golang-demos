import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';

import { MoneyInput } from '../../../../shared/directives/money-input';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { formatMonth } from '../../../../shared/utils/date';
import { currencyStep, fromMinorUnits, toMinorUnits } from '../../../../shared/utils/money';
import { Category } from '../../../categories/category.model';
import { Budget } from '../../budget.model';

export interface BudgetFormValue {
  categoryId: string;
  amount: number;
}

export interface BudgetFormDialogData {
  budget?: Budget;
  month: string;
  categories: Category[];
  categoryName?: string;
  currency: string;
  save: (value: BudgetFormValue) => Promise<void>;
}

@Component({
  selector: 'app-budget-form-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatSelectModule,
    MoneyInput,
    TranslatePipe,
  ],
  templateUrl: './budget-form-dialog.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BudgetFormDialog {
  protected readonly data = inject<BudgetFormDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(MatDialogRef<BudgetFormDialog>);

  protected readonly isEdit = !!this.data.budget;
  protected readonly monthLabel = computed(() => formatMonth(this.data.month));
  protected readonly step = currencyStep(this.data.currency);
  protected readonly saving = signal(false);

  protected readonly form = inject(NonNullableFormBuilder).group({
    categoryId: [this.data.budget?.categoryId ?? '', Validators.required],
    amount: [
      this.data.budget
        ? fromMinorUnits(this.data.budget.amount, this.data.currency)
        : (null as number | null),
      [Validators.required, Validators.min(this.step)],
    ],
  });

  protected async submit(): Promise<void> {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const value = this.form.getRawValue();

    this.saving.set(true);
    try {
      await this.data.save({
        categoryId: value.categoryId,
        amount: toMinorUnits(value.amount ?? 0, this.data.currency),
      });
      this.dialogRef.close(true);
    } catch {
    } finally {
      this.saving.set(false);
    }
  }
}
