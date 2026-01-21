// src/app/api/checkout/checkoutApi.ts

import { apiService } from '@/app/services/apiService';
import type {
  CreateCheckoutData,
  CheckoutResponse,
  CheckoutListParams,
} from './type';

export const checkoutApi = {
  // Create checkout
  createCheckout: (data: CreateCheckoutData) =>
    apiService.post<CheckoutResponse>('/core/v1/checkout', data),

  // Get checkout by ID
  getCheckoutById: (id: string) =>
    apiService.get<CheckoutResponse>(`/core/v1/checkout/${id}`),

  // Get checkout history/list
  getCheckoutHistory: (params?: CheckoutListParams) =>
    apiService.get<CheckoutResponse[]>('/core/v1/checkout', params || {}),

  // Cancel checkout
  cancelCheckout: (id: string) =>
    apiService.put<CheckoutResponse>(`/core/v1/checkout/${id}/cancel`, {}),

  // Update payment status (untuk admin)
  updatePaymentStatus: (id: string, status: 'paid' | 'cancelled') =>
    apiService.put<CheckoutResponse>(`/core/v1/checkout/${id}/payment`, {
      status,
    }),
};