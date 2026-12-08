import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

@Component({
  selector: 'app-skeleton',
  template: `
    @for (row of rows(); track row) {
      <div class="block" [style.height]="height()"></div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: 12px;
    }
    .block {
      border-radius: var(--fm-radius-sm);
      background: linear-gradient(
        90deg,
        color-mix(in srgb, var(--fm-text) 6%, transparent) 25%,
        color-mix(in srgb, var(--fm-text) 11%, transparent) 50%,
        color-mix(in srgb, var(--fm-text) 6%, transparent) 75%
      );
      background-size: 200% 100%;
      animation: shimmer 1.4s ease-in-out infinite;
    }
    @keyframes shimmer {
      from {
        background-position: 200% 0;
      }
      to {
        background-position: -200% 0;
      }
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Skeleton {
  readonly count = input(3);
  readonly height = input('56px');

  protected readonly rows = computed(() => Array.from({ length: this.count() }, (_, i) => i));
}
