import { Routes } from '@angular/router';

export const ACCOUNTS_ROUTES: Routes = [
  {
    path: '',
    title: 'nav.accounts',
    loadComponent: () => import('./pages/accounts-page/accounts-page').then((m) => m.AccountsPage),
  },
];
