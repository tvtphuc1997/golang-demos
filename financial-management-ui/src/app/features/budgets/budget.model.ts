export interface Budget {
  id: string;
  categoryId: string;
  month: string;
  amount: number;
  spent: number;
  remaining: number;
  createdAt: string;
  updatedAt: string;
}

export interface CreateBudget {
  categoryId: string;
  month: string;
  amount: number;
}

export interface UpdateBudget {
  amount: number;
}

export type BudgetStatus = 'ok' | 'warning' | 'over';

export function budgetPercent(budget: Pick<Budget, 'amount' | 'spent'>): number {
  return budget.amount > 0 ? Math.round((budget.spent / budget.amount) * 100) : 0;
}

export function budgetStatus(budget: Pick<Budget, 'amount' | 'spent'>): BudgetStatus {
  const percent = budgetPercent(budget);
  if (percent > 100) {
    return 'over';
  }
  return percent >= 80 ? 'warning' : 'ok';
}
