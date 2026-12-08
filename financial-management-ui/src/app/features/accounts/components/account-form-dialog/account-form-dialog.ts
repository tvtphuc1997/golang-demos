import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';

import { MoneyInput } from '../../../../shared/directives/money-input';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { ColorPicker } from '../../../../shared/components/color-picker/color-picker';
import { COLORS } from '../../../../shared/constants/options';
import { fromMinorUnits, toMinorUnits } from '../../../../shared/utils/money';
import { ACCOUNT_TYPES, Account, AccountType, SaveAccount } from '../../account.model';

export interface AccountFormDialogData {
  account?: Account;
  currency: string;
  save: (value: SaveAccount) => Promise<void>;
}

@Component({
  selector: 'app-account-form-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatSelectModule,
    MatSlideToggleModule,
    ColorPicker,
    MoneyInput,
    TranslatePipe,
  ],
  templateUrl: './account-form-dialog.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AccountFormDialog {
  protected readonly data = inject<AccountFormDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(MatDialogRef<AccountFormDialog>);

  protected readonly types = ACCOUNT_TYPES;
  protected readonly isEdit = !!this.data.account;
  protected readonly saving = signal(false);

  protected readonly form = inject(NonNullableFormBuilder).group({
    name: [this.data.account?.name ?? '', [Validators.required, Validators.maxLength(50)]],
    type: [this.data.account?.type ?? ('cash' as AccountType), Validators.required],
    openingBalance: [
      fromMinorUnits(this.data.account?.openingBalance ?? 0, this.data.currency),
      Validators.required,
    ],
    color: [this.data.account?.color ?? COLORS[6]],
    archived: [this.data.account?.archived ?? false],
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
        ...value,
        name: value.name.trim(),
        openingBalance: toMinorUnits(value.openingBalance ?? 0, this.data.currency),
      });
      this.dialogRef.close(true);
    } catch {
    } finally {
      this.saving.set(false);
    }
  }
}
