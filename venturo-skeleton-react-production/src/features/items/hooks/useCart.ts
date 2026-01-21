// src/features/items/hooks/useCart.ts

import { useState, useEffect } from 'react';
import type { Item } from '@/app/api/items/type';

export interface CartItem {
  itemId: string;
  name: string;
  price: number;
  qty: number;
  image_url?: string | null;
}

const CART_STORAGE_KEY = 'venturo_cart';
const QUANTITIES_STORAGE_KEY = 'venturo_quantities';

export const useCart = () => {
  // ✅ Initialize from localStorage
  const [cart, setCart] = useState<CartItem[]>(() => {
    try {
      const saved = localStorage.getItem(CART_STORAGE_KEY);
      return saved ? JSON.parse(saved) : [];
    } catch {
      return [];
    }
  });

  const [quantities, setQuantities] = useState<Record<string, number>>(() => {
    try {
      const saved = localStorage.getItem(QUANTITIES_STORAGE_KEY);
      return saved ? JSON.parse(saved) : {};
    } catch {
      return {};
    }
  });

  // ✅ Save to localStorage whenever cart changes
  useEffect(() => {
    try {
      localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(cart));
    } catch (error) {
      console.error('Failed to save cart:', error);
    }
  }, [cart]);

  // ✅ Save to localStorage whenever quantities change
  useEffect(() => {
    try {
      localStorage.setItem(QUANTITIES_STORAGE_KEY, JSON.stringify(quantities));
    } catch (error) {
      console.error('Failed to save quantities:', error);
    }
  }, [quantities]);

  const addToCart = (item: Item) => {
    const qty = quantities[item.id] || 1;

    setCart((prev) => {
      // Check if item already exists in cart
      const existingIndex = prev.findIndex((i) => i.itemId === String(item.id));

      if (existingIndex >= 0) {
        // Update quantity if exists
        const updated = [...prev];
        updated[existingIndex] = {
          ...updated[existingIndex],
          qty: updated[existingIndex].qty + qty,
        };
        return updated;
      }

      // Add new item
      return [
        ...prev,
        {
          itemId: String(item.id),
          name: item.name,
          price: item.price,
          qty,
          image_url: item.image_url,
        },
      ];
    });

    // Reset quantity to 1 after adding
    setQuantities((prev) => ({
      ...prev,
      [item.id]: 1,
    }));
  };

  const removeFromCart = (itemId: string) => {
    setCart((prev) => prev.filter((item) => item.itemId !== itemId));
  };

  const updateQuantity = (itemId: string, qty: number) => {
    if (qty < 1) return;
    
    setCart((prev) =>
      prev.map((item) =>
        item.itemId === itemId ? { ...item, qty } : item
      )
    );
  };

  const handleQuantityChange = (itemId: number | string, qty: number) => {
    if (qty < 1) return;
    
    setQuantities((prev) => ({
      ...prev,
      [itemId]: qty,
    }));
  };

  const clearCart = () => {
    setCart([]);
    setQuantities({});
    localStorage.removeItem(CART_STORAGE_KEY);
    localStorage.removeItem(QUANTITIES_STORAGE_KEY);
  };

  const getTotalPrice = () => {
    return cart.reduce((sum, item) => sum + item.price * item.qty, 0);
  };

  const getTotalItems = () => {
    return cart.reduce((sum, item) => sum + item.qty, 0);
  };

  return {
    cart,
    quantities,
    addToCart,
    removeFromCart,
    updateQuantity,
    handleQuantityChange,
    clearCart,
    getTotalPrice,
    getTotalItems,
  };
};