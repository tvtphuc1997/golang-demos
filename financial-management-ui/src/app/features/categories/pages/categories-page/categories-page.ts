import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatTabsModule } from '@angular/material/tabs';

import { I18nService } from '../../../../core/i18n/i18n.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { NotificationService } from '../../../../core/notification/notification.service';
import { confirmAction } from '../../../../shared/components/confirm-dialog/confirm-dialog';
import { EmptyState } from '../../../../shared/components/empty-state/empty-state';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { Skeleton } from '../../../../shared/components/skeleton/skeleton';
import { TranslationKey } from '../../../../core/i18n/translations/en';
import { FlowType } from '../../../../shared/models/flow-type';
import { CategoriesStore } from '../../categories.store';
import { Category } from '../../category.model';
import {
  CategoryFormDialog,
  CategoryFormDialogData,
} from '../../components/category-form-dialog/category-form-dialog';

@Component({
  selector: 'app-categories-page',
  imports: [
    MatButtonModule,
    MatIconModule,
    MatTabsModule,
    EmptyState,
    IconBubble,
    Skeleton,
    TranslatePipe,
  ],
  templateUrl: './categories-page.html',
  styleUrl: './categories-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CategoriesPage {
  protected readonly store = inject(CategoriesStore);
  private readonly dialog = inject(MatDialog);
  private readonly notifications = inject(NotificationService);
  private readonly i18n = inject(I18nService);

  protected readonly tabs: { type: FlowType; label: TranslationKey }[] = [
    { type: 'expense', label: 'common.expense' },
    { type: 'income', label: 'common.income' },
  ];
  protected readonly selectedType = signal<FlowType>('expense');
  protected readonly visible = computed(() =>
    this.selectedType() === 'expense' ? this.store.expense() : this.store.income(),
  );

  constructor() {
    this.store.load();
  }

  protected selectTab(index: number): void {
    this.selectedType.set(this.tabs[index].type);
  }

  protected openForm(category?: Category): void {
    const data: CategoryFormDialogData = {
      category,
      type: this.selectedType(),
      save: async ({ type, ...changes }) => {
        if (category) {
          await this.store.update(category.id, changes);
          this.notifications.success(this.i18n.t('categories.updated'));
        } else {
          await this.store.create({ type, ...changes });
          this.notifications.success(this.i18n.t('categories.created'));
        }
      },
    };
    this.dialog.open(CategoryFormDialog, { data, width: '520px' });
  }

  protected async remove(category: Category): Promise<void> {
    const confirmed = await confirmAction(this.dialog, {
      title: this.i18n.t('categories.deleteTitle'),
      message: this.i18n.t('categories.deleteMessage', { name: category.name }),
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(category.id);
      this.notifications.success(this.i18n.t('categories.deleted'));
    } catch {}
  }
}
