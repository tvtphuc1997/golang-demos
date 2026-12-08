import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';

import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { MoneyPipe } from '../../../../shared/pipes/money.pipe';
import { Account, accountTypeLabel } from '../../account.model';

@Component({
  selector: 'app-account-card',
  imports: [MatButtonModule, MatIconModule, MatMenuModule, IconBubble, MoneyPipe, TranslatePipe],
  template: `
    <div class="top">
      <app-icon-bubble [icon]="account().icon" [color]="account().color" [size]="44" />
      <div class="title">
        <strong>{{ account().name }}</strong>
        <span class="fm-muted">{{ typeLabel() | t }}</span>
      </div>
      <button mat-icon-button [matMenuTriggerFor]="menu" [attr.aria-label]="'common.actions' | t">
        <mat-icon>more_vert</mat-icon>
      </button>
      <mat-menu #menu="matMenu" xPosition="before">
        <button mat-menu-item (click)="edit.emit(account())">
          <mat-icon>edit</mat-icon>{{ 'common.edit' | t }}
        </button>
        <button mat-menu-item (click)="remove.emit(account())">
          <mat-icon>delete</mat-icon>{{ 'common.delete' | t }}
        </button>
      </mat-menu>
    </div>
    <div class="balance fm-figure" [class.fm-expense]="account().balance < 0">
      {{ account().balance | money }}
    </div>
    @if (account().archived) {
      <span class="badge">{{ 'common.archived' | t }}</span>
    }
  `,
  host: { class: 'fm-card fm-card--hover', '[class.archived]': 'account().archived' },
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
      gap: 20px;
      padding: 20px;
      overflow: hidden;
    }
    :host::before {
      content: '';
      position: absolute;
      inset: 0 0 auto;
      height: 3px;
      background: var(--accent);
    }
    :host(.archived) {
      opacity: 0.6;
    }
    .top {
      display: flex;
      align-items: center;
      gap: 12px;
    }
    .title {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
      font-size: 0.9rem;
    }
    .balance {
      font-size: 1.75rem;
    }
    .badge {
      position: absolute;
      right: 16px;
      bottom: 16px;
      padding: 2px 10px;
      border-radius: 999px;
      font-size: 0.75rem;
      background: var(--fm-border);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AccountCard {
  readonly account = input.required<Account>();
  readonly edit = output<Account>();
  readonly remove = output<Account>();

  protected readonly typeLabel = computed(() => accountTypeLabel(this.account().type));
}
