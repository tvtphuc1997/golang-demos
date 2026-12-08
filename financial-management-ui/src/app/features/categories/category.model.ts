import { Language } from '../../core/i18n/i18n.service';
import { FlowType } from '../../shared/models/flow-type';

export interface Category {
  id: string;
  key?: string;
  name: string;
  names?: CategoryNames;
  type: FlowType;
  icon: string;
  color: string;
  createdAt: string;
  updatedAt: string;
}

export type CategoryNames = Partial<Record<Language, string>>;

export interface CreateCategory {
  names: CategoryNames;
  type: FlowType;
  icon: string;
  color: string;
}

export type UpdateCategory = Omit<CreateCategory, 'type'>;

export const CATEGORY_ICONS: string[] = [
  'restaurant',
  'local_cafe',
  'local_grocery_store',
  'directions_car',
  'local_gas_station',
  'flight',
  'shopping_bag',
  'checkroom',
  'receipt_long',
  'bolt',
  'wifi',
  'smartphone',
  'home',
  'chair',
  'movie',
  'sports_esports',
  'fitness_center',
  'favorite',
  'medication',
  'school',
  'menu_book',
  'pets',
  'child_care',
  'card_giftcard',
  'redeem',
  'payments',
  'work',
  'trending_up',
  'savings',
  'attach_money',
  'volunteer_activism',
  'more_horiz',
];
