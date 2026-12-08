import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { BrandMark } from '../../../../shared/components/brand-mark/brand-mark';
import { LanguageSwitcher } from '../../../../shared/components/language-switcher/language-switcher';

@Component({
  selector: 'app-auth-layout',
  imports: [MatIconModule, BrandMark, LanguageSwitcher, TranslatePipe],
  templateUrl: './auth-layout.html',
  styleUrl: './auth-layout.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AuthLayout {
  readonly title = input.required<string>();
  readonly subtitle = input('');
}
