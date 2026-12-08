import { TranslationKey } from '../../core/i18n/translations/en';

export type AccountType = 'cash' | 'bank' | 'credit' | 'ewallet';

export interface Account {
  id: string;
  name: string;
  type: AccountType;
  openingBalance: number;
  balance: number;
  color: string;
  icon: string;
  archived: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface SaveAccount {
  name: string;
  type: AccountType;
  openingBalance: number;
  color: string;
  archived?: boolean;
}

export const ACCOUNT_TYPES: { value: AccountType; label: TranslationKey; icon: string }[] = [
  { value: 'cash', label: 'accounts.typeCash', icon: 'payments' },
  { value: 'bank', label: 'accounts.typeBank', icon: 'account_balance' },
  { value: 'credit', label: 'accounts.typeCredit', icon: 'credit_card' },
  { value: 'ewallet', label: 'accounts.typeEwallet', icon: 'account_balance_wallet' },
];

export function accountTypeLabel(type: AccountType): TranslationKey {
  return ACCOUNT_TYPES.find((t) => t.value === type)?.label ?? 'accounts.typeCash';
}
