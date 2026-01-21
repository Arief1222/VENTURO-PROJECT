import { useMutation } from '@tanstack/react-query';
import { apiService } from '@/app/services/apiService';

interface PayRequest {
  checkout_id: string;
  method: string;
  amount: number;
}

interface PayResponse {
  checkout_id: string;
  status: 'partial' | 'paid';
  message: string;
}

export const useCashierCheckout = () => {
  return useMutation({
    mutationFn: (data: PayRequest) =>
      apiService.post<PayResponse>('/cashier/pay', data),
  });
};
