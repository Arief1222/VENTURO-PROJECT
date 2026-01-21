// src/app/api/cashier/cashierApi.ts

import { apiService } from '@/app/services/apiService';
import type { PayRequest, PayResponse } from './type';

export const cashierApi = {
  pay: (data: PayRequest) =>
    apiService.post<PayResponse>('/cashier/pay', data),
};
