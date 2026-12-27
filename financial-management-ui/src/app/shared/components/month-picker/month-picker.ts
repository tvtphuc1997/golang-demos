import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDatepicker, MatDatepickerModule } from '@angular/material/datepicker';
import { MatIconModule } from '@angular/material/icon';

import { TranslatePipe } from '../../../core/i18n/translate.pipe';
import { addMonths, formatMonth, parseIsoDate, toIsoDate } from '../../utils/date';

@Component({
  selector: 'app-month-picker',
  imports: [MatButtonModule, MatDatepickerModule, MatIconModule, TranslatePipe],
  template: `
    <button mat-icon-button (click)="shift(-1)" [attr.aria-label]="'common.previousMonth' | t">
      <mat-icon>chevron_left</mat-icon>
    </button>
    <button
      mat-button
      class="label"
      aria-haspopup="dialog"
      [attr.aria-label]="('common.chooseMonth' | t) + ': ' + label()"
      (click)="picker.open()"
    >
      {{ label() }}
      <mat-icon iconPositionEnd>arrow_drop_down</mat-icon>
    </button>
    <input
      class="anchor"
      tabindex="-1"
      aria-hidden="true"
      readonly
      [matDatepicker]="picker"
      [value]="selected()"
    />
    <mat-datepicker
      #picker
      startView="year"
      [startAt]="selected()"
      (monthSelected)="pick($event, picker)"
    />
    <button mat-icon-button (click)="shift(1)" [attr.aria-label]="'common.nextMonth' | t">
      <mat-icon>chevron_right</mat-icon>
    </button>
  `,
  styles: `
    :host {
      position: relative;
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
    .anchor {
      position: absolute;
      inset: 0;
      width: 100%;
      padding: 0;
      border: 0;
      opacity: 0;
      pointer-events: none;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MonthPicker {
  readonly month = input.required<string>();
  readonly monthChange = output<string>();

  protected readonly label = computed(() => formatMonth(this.month()));
  protected readonly selected = computed(() => parseIsoDate(`${this.month()}-01`));

  protected shift(delta: number): void {
    this.monthChange.emit(addMonths(this.month(), delta));
  }

  protected pick(date: Date, picker: MatDatepicker<Date>): void {
    picker.close();
    const month = toIsoDate(date).slice(0, 7);
    if (month !== this.month()) {
      this.monthChange.emit(month);
    }
  }
}
