import { useQuery } from '@tanstack/react-query';
import { apiService } from '@/app/services/apiService';

export interface CashierItem {
  id: number;
  name: string;
  price: number;
}

export const useCashierItems = () => {
  return useQuery({
    queryKey: ['cashier-items'],
    queryFn: async () => {
      const res = await apiService.get<CashierItem[]>('/core/v1/items');
      return res.data;
    },
  });
};
