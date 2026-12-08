import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { TranslatePipe } from '../../../core/i18n/translate.pipe';
import { addMonths, currentMonth, formatMonth } from '../../utils/date';

@Component({
  selector: 'app-month-picker',
  imports: [MatButtonModule, MatIconModule, TranslatePipe],
  template: `
    <button mat-icon-button (click)="shift(-1)" [attr.aria-label]="'common.previousMonth' | t">
      <mat-icon>chevron_left</mat-icon>
    </button>
    <button mat-button class="label" (click)="monthChange.emit(thisMonth)" [disabled]="isCurrent()">
      {{ label() }}
    </button>
    <button mat-icon-button (click)="shift(1)" [attr.aria-label]="'common.nextMonth' | t">
      <mat-icon>chevron_right</mat-icon>
    </button>
  `,
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      gap: 2px;
      padding: 2px;
      border: 1px solid var(--fm-border);
      border-radius: 999px;
      background: var(--fm-card);
    }
    .label {
      min-width: 150px;
      font-weight: 600;
      color: var(--fm-text) !important;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MonthPicker {
  readonly month = input.required<string>();
  readonly monthChange = output<string>();

  protected readonly thisMonth = currentMonth();
  protected readonly label = computed(() => formatMonth(this.month()));
  protected readonly isCurrent = computed(() => this.month() === this.thisMonth);

  protected shift(delta: number): void {
    this.monthChange.emit(addMonths(this.month(), delta));
  }
}
