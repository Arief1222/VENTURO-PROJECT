// src/features/cashier/hooks/useCashierCart.ts

import { useState } from 'react';
import type { CashierItem } from './useCashierItems';

export interface CartItem extends CashierItem {
  qty: number;
}

export const useCashierCart = () => {
  const [cart, setCart] = useState<CartItem[]>([]);

  const addItem = (item: CashierItem) => {
    setCart((prev) => {
      const found = prev.find((i) => i.id === item.id);
      if (found) {
        return prev.map((i) =>
          i.id === item.id ? { ...i, qty: i.qty + 1 } : i
        );
      }
      return [...prev, { ...item, qty: 1 }];
    });
  };

  const updateQty = (id: number, qty: number) => {
    if (qty <= 0) return;
    setCart((prev) => prev.map((i) => (i.id === id ? { ...i, qty } : i)));
  };

  const removeItem = (id: number) => {
    setCart((prev) => prev.filter((i) => i.id !== id));
  };

  const clearCart = () => {
    setCart([]);
  };

  const total = cart.reduce((sum, i) => sum + i.price * i.qty, 0);

  return {
    cart,
    total,
    addItem,
    updateQty,
    removeItem,
    clearCart,
  };
};