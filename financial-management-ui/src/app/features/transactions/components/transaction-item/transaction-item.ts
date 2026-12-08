import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';

import { TranslatePipe } from '../../../../core/i18n/translate.pipe';
import { Amount } from '../../../../shared/components/amount/amount';
import { IconBubble } from '../../../../shared/components/icon-bubble/icon-bubble';
import { Account } from '../../../accounts/account.model';
import { Category } from '../../../categories/category.model';
import { Transaction } from '../../transaction.model';

@Component({
  selector: 'app-transaction-item',
  imports: [MatButtonModule, MatIconModule, MatMenuModule, Amount, IconBubble, TranslatePipe],
  template: `
    <button type="button" class="main" (click)="edit.emit(transaction())">
      <app-icon-bubble
        [icon]="category()?.icon ?? 'help'"
        [color]="category()?.color ?? '#5F6B73'"
      />
      <span class="text">
        <strong>{{ category()?.name ?? ('common.unknownCategory' | t) }}</strong>
        <span class="fm-muted">
          {{ account()?.name ?? ('common.unknownAccount' | t) }}
          @if (transaction().note) {
            · {{ transaction().note }}
          }
        </span>
      </span>
      <app-amount [value]="transaction().amount" [type]="transaction().type" />
    </button>
    <button mat-icon-button [matMenuTriggerFor]="menu" [attr.aria-label]="'common.actions' | t">
      <mat-icon>more_vert</mat-icon>
    </button>
    <mat-menu #menu="matMenu" xPosition="before">
      <button mat-menu-item (click)="edit.emit(transaction())">
        <mat-icon>edit</mat-icon>{{ 'common.edit' | t }}
      </button>
      <button mat-menu-item (click)="remove.emit(transaction())">
        <mat-icon>delete</mat-icon>{{ 'common.delete' | t }}
      </button>
    </mat-menu>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: 4px;
      padding-right: 4px;
      border-radius: var(--fm-radius-sm);
      transition: background var(--fm-transition);
    }
    :host:hover {
      background: color-mix(in srgb, var(--fm-text) 4%, transparent);
    }
    .main {
      display: flex;
      flex: 1;
      align-items: center;
      gap: 12px;
      min-width: 0;
      padding: 10px 12px;
      border: 0;
      font: inherit;
      color: inherit;
      text-align: left;
      background: none;
      cursor: pointer;
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .text span {
      overflow: hidden;
      font-size: 0.85rem;
      white-space: nowrap;
      text-overflow: ellipsis;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TransactionItem {
  readonly transaction = input.required<Transaction>();
  readonly category = input<Category>();
  readonly account = input<Account>();
  readonly edit = output<Transaction>();
  readonly remove = output<Transaction>();
}
