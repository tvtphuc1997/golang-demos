import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { MatSidenavModule } from '@angular/material/sidenav';
import { MatTooltipModule } from '@angular/material/tooltip';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

import { BrandMark } from '../../../shared/components/brand-mark/brand-mark';
import { LanguageSwitcher } from '../../../shared/components/language-switcher/language-switcher';
import { AuthService } from '../../auth/auth.service';
import { TranslatePipe } from '../../i18n/translate.pipe';
import { TranslationKey } from '../../i18n/translations/en';
import { ThemeService } from '../../theme/theme.service';
import { COMPACT, mediaQuery } from '../media-query';

interface NavItem {
  path: string;
  label: TranslationKey;
  icon: string;
}

@Component({
  selector: 'app-shell',
  imports: [
    RouterOutlet,
    RouterLink,
    RouterLinkActive,
    MatButtonModule,
    MatIconModule,
    MatMenuModule,
    MatSidenavModule,
    MatTooltipModule,
    BrandMark,
    LanguageSwitcher,
    TranslatePipe,
  ],
  templateUrl: './shell.html',
  styleUrl: './shell.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Shell {
  protected readonly auth = inject(AuthService);
  protected readonly theme = inject(ThemeService);
  private readonly router = inject(Router);

  protected readonly navItems: NavItem[] = [
    { path: '/dashboard', label: 'nav.dashboard', icon: 'space_dashboard' },
    { path: '/transactions', label: 'nav.transactions', icon: 'receipt_long' },
    { path: '/accounts', label: 'nav.accounts', icon: 'account_balance_wallet' },
    { path: '/categories', label: 'nav.categories', icon: 'category' },
    { path: '/budgets', label: 'nav.budgets', icon: 'savings' },
  ];

  protected readonly isHandset = mediaQuery(COMPACT);

  protected readonly initials = computed(() =>
    (this.auth.currentUser()?.name ?? '?')
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0].toUpperCase())
      .join(''),
  );

  protected quickAdd(): void {
    void this.router.navigate(['/transactions'], { queryParams: { add: 1 } });
  }
}
