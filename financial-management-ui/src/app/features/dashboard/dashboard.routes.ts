import { Routes } from '@angular/router';
import {
  ArcElement,
  CategoryScale,
  DoughnutController,
  Filler,
  LineController,
  LineElement,
  LinearScale,
  PointElement,
  Tooltip,
} from 'chart.js';
import { provideCharts } from 'ng2-charts';

export const DASHBOARD_ROUTES: Routes = [
  {
    path: '',
    title: 'nav.dashboard',
    providers: [
      provideCharts({
        registerables: [
          DoughnutController,
          ArcElement,
          LineController,
          LineElement,
          PointElement,
          CategoryScale,
          LinearScale,
          Filler,
          Tooltip,
        ],
      }),
    ],
    loadComponent: () =>
      import('./pages/dashboard-page/dashboard-page').then((m) => m.DashboardPage),
  },
];
