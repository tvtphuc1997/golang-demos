import { Transaction } from '../transactions/transaction.model';

export interface CategorySpending {
  categoryId: string;
  name: string;
  icon: string;
  color: string;
  amount: number;
}

export interface DashboardSummary {
  month: string;
  totalBalance: number;
  income: number;
  expense: number;
  net: number;
  spendingByCategory: CategorySpending[];
  recentTransactions: Transaction[];
}

export type TrendPeriod = 'week' | 'month' | 'year';

export interface TrendPoint {
  start: string;
  income: number;
  expense: number;
}

export interface Trend {
  period: TrendPeriod;
  points: TrendPoint[];
}
