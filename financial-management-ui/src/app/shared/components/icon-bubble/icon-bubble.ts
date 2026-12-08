import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-icon-bubble',
  imports: [MatIconModule],
  template: `<mat-icon>{{ icon() }}</mat-icon>`,
  host: {
    '[style.--bubble-color]': 'color()',
    '[style.--bubble-size.px]': 'size()',
  },
  styles: `
    :host {
      display: inline-grid;
      place-items: center;
      flex-shrink: 0;
      width: var(--bubble-size);
      height: var(--bubble-size);
      border-radius: 50%;
      color: var(--bubble-color);
      background: color-mix(in srgb, var(--bubble-color) 16%, transparent);
    }
    mat-icon {
      font-size: calc(var(--bubble-size) * 0.5);
      width: auto;
      height: auto;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class IconBubble {
  readonly icon = input.required<string>();
  readonly color = input('#5F6B73');
  readonly size = input(40);
}
