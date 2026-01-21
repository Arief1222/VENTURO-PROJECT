import { apiService } from '@/app/services/apiService';
import type { Receiving, CreateReceivingData, UpdateReceivingData, ListReceivingsParams } from './type';

export const receivingApi = {
  createReceiving: (data: CreateReceivingData) =>
    apiService.post<Receiving>('/core/v1/receivings', data),

  listReceivings: (params?: ListReceivingsParams) =>
    apiService.get<Receiving[]>('/core/v1/receivings', params || {}),

  getReceivingById: (id: string) =>
    apiService.get<Receiving>(`/core/v1/receivings/${id}`),

  updateReceiving: (id: string, data: UpdateReceivingData) =>
    apiService.put<Receiving>(`/core/v1/receivings/${id}`, data),

  deleteReceiving: (id: string) =>
    apiService.delete<void>(`/core/v1/receivings/${id}`),

  postReceiving: (id: string) =>
    apiService.post<{ message: string }>(`/core/v1/receivings/${id}/post`, {}),
};
