import { Routes } from '@angular/router';

export const TRANSACTIONS_ROUTES: Routes = [
  {
    path: '',
    title: 'nav.transactions',
    loadComponent: () =>
      import('./pages/transactions-page/transactions-page').then((m) => m.TransactionsPage),
  },
];
