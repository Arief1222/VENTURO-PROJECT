// src/app/api/cashier/type.ts

export interface PayRequest {
  checkout_id: string;
  method: 'cash' | 'qris' | 'transfer';
  amount: number;
}

export interface PayResponse {
  checkout_id: string;
  status: 'paid' | 'partial';
  message: string;
}
