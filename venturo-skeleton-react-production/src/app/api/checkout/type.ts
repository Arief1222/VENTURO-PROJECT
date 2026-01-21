// src/app/api/checkout/type.ts

export interface CheckoutItem {
  item_id: number;
  name: string;
  qty: number;
  price: number;
}

export interface CheckoutPayment {
  method: string;
  amount: number;
}

export interface CreateCheckoutData {
  payment_method: string;
  items: CheckoutItem[];
  payments: CheckoutPayment[];
}

export interface CheckoutResponse {
  checkout_id: string; // ✅ Backend return 'checkout_id'
  status: string;
  total_amount?: number;
  created_at?: string;
}

export interface CheckoutListParams {
  page?: number;
  limit?: number;
  status?: 'pending' | 'paid' | 'cancelled';
}