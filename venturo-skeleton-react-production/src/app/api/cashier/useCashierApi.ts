// src/app/api/cashier/useCashierApi.ts

import {
  useMutation,
  useQueryClient,
  UseMutationOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';
import { cashierApi } from './cashierApi';
import type { PayRequest, PayResponse } from './type';

// Query Keys
export const cashierKeys = {
  all: ['cashier'] as const,
  pay: () => [...cashierKeys.all, 'pay'] as const,
};

// PAY CHECKOUT
export const usePayCheckout = (
  options?: UseMutationOptions<
    AxiosResponse<PayResponse>,
    AxiosError,
    PayRequest
  >
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: PayRequest) => cashierApi.pay(data),
    onSuccess: (response, variables, ...args) => {
      // 🔄 invalidate checkout data karena status bisa berubah
      queryClient.invalidateQueries({ queryKey: ['checkout'] });

      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};
