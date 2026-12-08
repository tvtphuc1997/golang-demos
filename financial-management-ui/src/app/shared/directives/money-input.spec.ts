import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { FormControl, ReactiveFormsModule } from '@angular/forms';

import { MoneyInput } from './money-input';

@Component({
  imports: [ReactiveFormsModule, MoneyInput],
  template: `<input [formControl]="control" [appMoneyInput]="currency()" [allowNegative]="negative()" />`,
})
class Host {
  readonly control = new FormControl<number | null>(null);
  readonly currency = signal('VND');
  readonly negative = signal(false);
}

function setup(currency: string, negative = false) {
  const fixture = TestBed.createComponent(Host);
  fixture.componentInstance.currency.set(currency);
  fixture.componentInstance.negative.set(negative);
  fixture.detectChanges();
  const input: HTMLInputElement = fixture.nativeElement.querySelector('input');
  const type = (value: string, data: string | null = value.slice(-1)) => {
    input.value = value;
    input.setSelectionRange(value.length, value.length);
    input.dispatchEvent(new InputEvent('input', { data }));
  };
  return { fixture, input, type, control: fixture.componentInstance.control };
}

describe('MoneyInput', () => {
  it('groups VND with dots and has no decimals', () => {
    const { input, type, control } = setup('VND');
    type('1500000');
    expect(input.value).toBe('1.500.000');
    expect(control.value).toBe(1500000);
    type('1.500.000,5', ',');
    expect(input.value).toBe('15.000.005');
  });

  it('groups USD with commas and keeps two decimals', () => {
    const { input, type, control } = setup('USD');
    type('1234.567');
    expect(input.value).toBe('1,234.56');
    expect(control.value).toBe(1234.56);
  });

  it('uses a comma as the EUR decimal, also when a dot is typed', () => {
    const { input, type, control } = setup('EUR');
    type('1234.', '.');
    expect(input.value).toBe('1.234,');
    type('1.234,5', '5');
    expect(control.value).toBe(1234.5);
  });

  it('formats a value set from code', () => {
    const { fixture, input, control } = setup('USD');
    control.setValue(2500.5);
    fixture.detectChanges();
    expect(input.value).toBe('2,500.50');
  });

  it('allows a minus sign only when asked', () => {
    const plain = setup('VND');
    plain.type('-5000');
    expect(plain.control.value).toBe(5000);
    const negative = setup('VND', true);
    negative.type('-5000');
    expect(negative.input.value).toBe('-5.000');
    expect(negative.control.value).toBe(-5000);
  });

  it('gives null when empty', () => {
    const { type, control } = setup('VND');
    type('', null);
    expect(control.value).toBeNull();
  });
});
