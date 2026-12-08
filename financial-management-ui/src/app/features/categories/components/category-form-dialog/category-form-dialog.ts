import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import {
  AbstractControl,
  NonNullableFormBuilder,
  ReactiveFormsModule,
  ValidationErrors,
  Validators,
} from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatButtonToggleModule } from '@angular/material/button-toggle';
import { MAT_DIALOG_DATA, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

import { I18nService, LANGUAGES, Language } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { ColorPicker } from '../../../../shared/components/color-picker/color-picker';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { COLORS } from '../../../../shared/constants/options';
import { FlowType } from '../../../../shared/models/flow-type';
import { CATEGORY_ICONS, Category, CategoryNames, CreateCategory } from '../../category.model';

const PLACEHOLDERS: Record<Language, string> = { en: 'e.g. Coffee', vi: 'VD: Cà phê' };

function atLeastOneName(group: AbstractControl): ValidationErrors | null {
  const values = Object.values(group.value as Record<string, string>);
  return values.some((v) => v.trim() !== '') ? null : { required: true };
}

function initialNames(category: Category | undefined, current: Language): CategoryNames {
  if (!category) {
    return {};
  }
  return category.names && Object.keys(category.names).length > 0
    ? category.names
    : { [current]: category.name };
}

export interface CategoryFormDialogData {
  category?: Category;
  type: FlowType;
  save: (value: CreateCategory) => Promise<void>;
}

@Component({
  selector: 'app-category-form-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatButtonModule,
    MatButtonToggleModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    ColorPicker,
    IconBubble,
    TranslatePipe,
  ],
  templateUrl: './category-form-dialog.html',
  styleUrl: './category-form-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CategoryFormDialog {
  protected readonly data = inject<CategoryFormDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(MatDialogRef<CategoryFormDialog>);

  protected readonly icons = CATEGORY_ICONS;
  protected readonly isEdit = !!this.data.category;
  protected readonly saving = signal(false);
  private readonly i18n = inject(I18nService);
  private readonly fb = inject(NonNullableFormBuilder);

  protected readonly languages = [...LANGUAGES].sort(
    (a, b) => Number(b.code === this.i18n.language()) - Number(a.code === this.i18n.language()),
  );
  protected readonly placeholders = PLACEHOLDERS;
  private readonly startNames = initialNames(this.data.category, this.i18n.language());

  protected readonly form = this.fb.group({
    names: this.fb.group(
      Object.fromEntries(
        LANGUAGES.map((l) => [l.code, [this.startNames[l.code] ?? '', Validators.maxLength(50)]]),
      ) as Record<Language, [string, ReturnType<typeof Validators.maxLength>]>,
      { validators: atLeastOneName },
    ),
    type: [{ value: this.data.category?.type ?? this.data.type, disabled: this.isEdit }],
    icon: [this.data.category?.icon ?? CATEGORY_ICONS[0]],
    color: [this.data.category?.color ?? COLORS[0]],
  });

  protected async submit(): Promise<void> {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const value = this.form.getRawValue();

    this.saving.set(true);
    try {
      const names: CategoryNames = {};
      for (const { code } of LANGUAGES) {
        const name = value.names[code].trim();
        if (name) {
          names[code] = name;
        }
      }
      await this.data.save({ ...value, names });
      this.dialogRef.close(true);
    } catch {
    } finally {
      this.saving.set(false);
    }
  }
}
