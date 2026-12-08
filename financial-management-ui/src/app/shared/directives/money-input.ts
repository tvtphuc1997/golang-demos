import {
  Directive,
  ElementRef,
  booleanAttribute,
  computed,
  forwardRef,
  inject,
  input,
} from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';

import { currencyDigits, numberSeparators } from '../utils/money';

const MAX_INTEGER_DIGITS = 15;

@Directive({
  selector: 'input[appMoneyInput]',
  host: {
    type: 'text',
    autocomplete: 'off',
    '[attr.inputmode]': 'allowNegative() ? "text" : digits() > 0 ? "decimal" : "numeric"',
    '(input)': 'onInput($event)',
    '(blur)': 'onTouched()',
  },
  providers: [
    { provide: NG_VALUE_ACCESSOR, useExisting: forwardRef(() => MoneyInput), multi: true },
  ],
})
export class MoneyInput implements ControlValueAccessor {
  readonly currency = input.required<string>({ alias: 'appMoneyInput' });
  readonly allowNegative = input(false, { transform: booleanAttribute });

  private readonly element = inject<ElementRef<HTMLInputElement>>(ElementRef).nativeElement;
  protected readonly digits = computed(() => currencyDigits(this.currency()));
  private readonly separators = computed(() => numberSeparators(this.currency()));

  private onChange: (value: number | null) => void = () => undefined;
  protected onTouched: () => void = () => undefined;

  writeValue(value: number | null | undefined): void {
    this.element.value =
      value === null || value === undefined || Number.isNaN(value) ? '' : this.format(value);
  }

  registerOnChange(fn: (value: number | null) => void): void {
    this.onChange = fn;
  }

  registerOnTouched(fn: () => void): void {
    this.onTouched = fn;
  }

  setDisabledState(disabled: boolean): void {
    this.element.disabled = disabled;
  }

  protected onInput(event: Event): void {
    const { decimal } = this.separators();
    const typed = (event as InputEvent).data;
    let raw = this.element.value;
    const caret = this.element.selectionStart ?? raw.length;

    if (
      this.digits() > 0 &&
      (typed === '.' || typed === ',') &&
      typed !== decimal &&
      !raw
        .slice(0, caret - 1)
        .concat(raw.slice(caret))
        .includes(decimal)
    ) {
      raw = raw.slice(0, caret - 1) + decimal + raw.slice(caret);
    }

    const keptBeforeCaret = this.clean(raw.slice(0, caret)).length;
    const cleaned = this.clean(raw);
    const display = this.display(cleaned);
    this.element.value = display;

    const position = this.caretPosition(display, keptBeforeCaret);
    this.element.setSelectionRange(position, position);

    this.onChange(this.toNumber(cleaned));
  }

  private clean(text: string): string {
    const { decimal } = this.separators();
    let result = '';
    let seenDecimal = false;
    let fraction = 0;
    for (const char of text) {
      if (char >= '0' && char <= '9') {
        if (seenDecimal) {
          if (fraction >= this.digits()) {
            continue;
          }
          fraction++;
        }
        result += char;
      } else if (char === decimal && !seenDecimal && this.digits() > 0) {
        seenDecimal = true;
        result += '.';
      } else if (char === '-' && this.allowNegative() && result === '') {
        result = '-';
      }
    }
    return result;
  }

  private display(cleaned: string): string {
    const { group, decimal } = this.separators();
    const negative = cleaned.startsWith('-');
    const [integerPart, fractionPart] = cleaned.replace('-', '').split('.');
    let integer = integerPart.replace(/^0+(?=\d)/, '').slice(0, MAX_INTEGER_DIGITS);
    if (integer === '' && fractionPart !== undefined) {
      integer = '0';
    }
    const grouped = integer.replace(/\B(?=(\d{3})+(?!\d))/g, group);
    return (
      (negative ? '-' : '') + grouped + (fractionPart !== undefined ? decimal + fractionPart : '')
    );
  }

  private caretPosition(display: string, kept: number): number {
    if (kept === 0) {
      return 0;
    }
    const { group } = this.separators();
    let count = 0;
    for (let i = 0; i < display.length; i++) {
      if (display[i] !== group) {
        count++;
      }
      if (count === kept) {
        return i + 1;
      }
    }
    return display.length;
  }

  private toNumber(cleaned: string): number | null {
    const value = Number(cleaned);
    return cleaned === '' || cleaned === '-' || cleaned === '.' || Number.isNaN(value)
      ? null
      : value;
  }

  private format(value: number): string {
    const fixed = Number.isInteger(value)
      ? String(Math.trunc(value))
      : value.toFixed(this.digits());
    return this.display(fixed);
  }
}
