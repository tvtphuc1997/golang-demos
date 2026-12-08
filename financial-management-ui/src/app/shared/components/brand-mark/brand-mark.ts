import { ChangeDetectionStrategy, Component, input } from '@angular/core';

@Component({
  selector: 'app-brand-mark',
  template: `
    <svg viewBox="0 0 40 40" aria-hidden="true">
      <rect width="40" height="40" rx="10" class="tile" />
      <rect x="10" y="22" width="5" height="9" rx="1.5" class="bar" />
      <rect x="17.5" y="16" width="5" height="15" rx="1.5" class="bar" />
      <rect x="25" y="9" width="5" height="22" rx="1.5" class="bar" />
    </svg>
  `,
  host: { '[style.--mark-size.px]': 'size()' },
  styles: `
    :host {
      display: inline-block;
      flex-shrink: 0;
      width: var(--mark-size);
      height: var(--mark-size);
    }
    svg {
      display: block;
      width: 100%;
      height: 100%;
    }
    .tile {
      fill: var(--fm-brass-soft);
    }
    .bar {
      fill: #0f3a46;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BrandMark {
  readonly size = input(36);
}
