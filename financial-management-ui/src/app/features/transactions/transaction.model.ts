import { FlowType } from '../../shared/models/flow-type';

export interface Transaction {
  id: string;
  accountId: string;
  categoryId: string;
  type: FlowType;
  amount: number;
  date: string;
  note: string;
  createdAt: string;
  updatedAt: string;
}

export interface SaveTransaction {
  accountId: string;
  categoryId: string;
  amount: number;
  date: string;
  note: string;
}

export interface TransactionFilter {
  month: string;
  accountId: string;
  categoryId: string;
  type: FlowType | '';
  q: string;
  page: number;
  limit: number;
}

export interface TransactionDay {
  date: string;
  items: Transaction[];
  income: number;
  expense: number;
}

export function groupByDay(transactions: Transaction[]): TransactionDay[] {
  const days = new Map<string, TransactionDay>();
  for (const t of transactions) {
    const day = days.get(t.date) ?? { date: t.date, items: [], income: 0, expense: 0 };
    day.items.push(t);
    day[t.type] += t.amount;
    days.set(t.date, day);
  }
  return [...days.values()];
}
