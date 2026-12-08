import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

@Component({
  selector: 'app-progress-bar',
  template: `<div class="fill" [style.width.%]="width()"></div>`,
  host: {
    role: 'progressbar',
    '[attr.aria-valuenow]': 'percent()',
    'aria-valuemin': '0',
    'aria-valuemax': '100',
    '[class]': 'status()',
  },
  styles: `
    :host {
      display: block;
      height: 10px;
      overflow: hidden;
      border-radius: 999px;
      background: color-mix(in srgb, var(--fm-text) 8%, transparent);
      --bar: var(--fm-income);
    }
    :host(.warning) {
      --bar: var(--fm-warning);
    }
    :host(.over) {
      --bar: var(--fm-expense);
    }
    .fill {
      height: 100%;
      border-radius: inherit;
      background: var(--bar);
      transform-origin: left;
      animation: grow 700ms var(--fm-ease) both;
      transition: width 500ms var(--fm-ease);
    }
    @keyframes grow {
      from {
        transform: scaleX(0);
      }
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProgressBar {
  readonly value = input.required<number>();
  readonly max = input.required<number>();

  protected readonly percent = computed(() =>
    this.max() > 0 ? Math.round((this.value() / this.max()) * 100) : 0,
  );
  protected readonly width = computed(() => Math.min(this.percent(), 100));
  protected readonly status = computed(() => {
    const percent = this.percent();
    if (percent > 100) {
      return 'over';
    }
    return percent >= 80 ? 'warning' : 'ok';
  });
}
