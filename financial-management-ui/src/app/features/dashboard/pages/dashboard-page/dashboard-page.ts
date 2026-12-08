import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatButtonToggleModule } from '@angular/material/button-toggle';
import { MatIconModule } from '@angular/material/icon';
import { RouterLink } from '@angular/router';

import { AuthService } from '../../../../core/auth/auth.service';
import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { TranslationKey } from '../../../../core/i18n/translations/en';
import { ThemeService } from '../../../../core/theme/theme.service';
import { Amount } from '../../../../shared/components/amount/amount';
import { EmptyState } from '../../../../shared/components/empty-state/empty-state';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { MonthPicker } from '../../../../shared/components/month-picker/month-picker';
import { Skeleton } from '../../../../shared/components/skeleton/skeleton';
import { formatDay } from '../../../../shared/utils/date';
import { AccountsStore } from '../../../accounts/accounts.store';
import { CategoriesStore } from '../../../categories/categories.store';
import { SpendingChart } from '../../components/spending-chart/spending-chart';
import { StatCard } from '../../components/stat-card/stat-card';
import { TrendChart } from '../../components/trend-chart/trend-chart';
import { TrendPeriod } from '../../dashboard.model';
import { DashboardStore } from '../../dashboard.store';

@Component({
  selector: 'app-dashboard-page',
  imports: [
    MatButtonModule,
    MatButtonToggleModule,
    MatIconModule,
    RouterLink,
    Amount,
    EmptyState,
    IconBubble,
    MonthPicker,
    Skeleton,
    SpendingChart,
    StatCard,
    TrendChart,
    TranslatePipe,
  ],
  templateUrl: './dashboard-page.html',
  styleUrl: './dashboard-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DashboardPage {
  protected readonly store = inject(DashboardStore);
  protected readonly categories = inject(CategoriesStore);
  protected readonly accounts = inject(AccountsStore);
  protected readonly auth = inject(AuthService);
  protected readonly theme = inject(ThemeService);

  protected readonly periods: { value: TrendPeriod; label: TranslationKey }[] = [
    { value: 'week', label: 'dashboard.weeks' },
    { value: 'month', label: 'dashboard.months' },
    { value: 'year', label: 'dashboard.years' },
  ];

  protected readonly formatDay = formatDay;
  protected readonly firstName = computed(() => this.auth.currentUser()?.name.split(' ')[0] ?? '');
  protected readonly greeting = greeting();

  constructor() {
    this.categories.load();
    this.accounts.load();
    this.store.setMonth(this.store.month());
  }

  protected changeMonth(month: string): void {
    this.store.setMonth(month);
  }
}

function greeting(): TranslationKey {
  const hour = new Date().getHours();
  if (hour < 12) {
    return 'dashboard.goodMorning';
  }
  return hour < 18 ? 'dashboard.goodAfternoon' : 'dashboard.goodEvening';
}
