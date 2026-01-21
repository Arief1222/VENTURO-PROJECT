/**
 * Permission Constants
 * Centralized permission definitions
 */

export const PERMISSIONS = {
  // User permissions
  USER_VIEW: 'users.read',
  USER_CREATE: 'users.create',
  USER_EDIT: 'users.update',
  USER_DELETE: 'users.delete',

  // Role permissions
  ROLE_VIEW: 'roles.read',
  ROLE_CREATE: 'roles.create',
  ROLE_EDIT: 'roles.update',
  ROLE_DELETE: 'roles.delete',

  // Item permissions
  ITEMS_VIEW: 'items.read',
  ITEMS_CREATE: 'items.create',
  ITEMS_EDIT: 'items.update',
  ITEMS_DELETE: 'items.delete',

  // Supplier permissions
  SUPPLIER_VIEW: 'suppliers.read',
  SUPPLIER_CREATE: 'suppliers.create',
  SUPPLIER_EDIT: 'suppliers.update',
  SUPPLIER_DELETE: 'suppliers.delete',

  // Warehouse permissions
  WAREHOUSE_VIEW: 'warehouse.read',
  WAREHOUSE_CREATE: 'warehouse.create',
  WAREHOUSE_EDIT: 'warehouse.update',
  WAREHOUSE_DELETE: 'warehouse.delete',

  // Receiving permissions
  RECEIVINGS_VIEW: 'receivings.read',
  RECEIVINGS_CREATE: 'receivings.create',
  RECEIVINGS_UPDATE: 'receivings.update',
  RECEIVINGS_DELETE: 'receivings.delete',
  RECEIVINGS_POST: 'receivings.post',

  // Issuing permissions
  ISSUINGS_VIEW: 'issuings.read',
  ISSUINGS_CREATE: 'issuings.create',
  ISSUINGS_UPDATE: 'issuings.update',
  ISSUINGS_DELETE: 'issuings.delete',
  ISSUINGS_POST: 'issuings.post',

  // Stock Adjustment permissions
STOCK_ADJUSTMENTS_VIEW: 'stock_adjustments.read',
STOCK_ADJUSTMENTS_CREATE: 'stock_adjustments.create',
STOCK_ADJUSTMENTS_UPDATE: 'stock_adjustments.update',
STOCK_ADJUSTMENTS_DELETE: 'stock_adjustments.delete',
STOCK_ADJUSTMENTS_SUBMIT: 'stock_adjustments.submit',   // kirim ke atasan
STOCK_ADJUSTMENTS_APPROVE: 'stock_adjustments.approve', // atasan approve + posting
STOCK_ADJUSTMENTS_REJECT: 'stock_adjustments.reject',   // atasan reject

// checkout permissions
CHECKOUT_VIEW: 'checkout.read',
CHECKOUT_CREATE: 'checkout.create',
CHECKOUT_UPDATE: 'checkout.update',
CHECKOUT_DELETE: 'checkout.delete',

// cashier permissions
CASHIER_VIEW: 'cashier.read',
CASHIER_CREATE: 'cashier.create',
CASHIER_UPDATE: 'cashier.update',
CASHIER_DELETE: 'cashier.delete',


  // Add more permissions as needed
} as const;

export type Permission = typeof PERMISSIONS[keyof typeof PERMISSIONS];
