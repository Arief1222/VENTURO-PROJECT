import { apiService } from '@/app/services/apiService';
import type { CreateDraftPayload, UpdateDraftPayload, RejectPayload } from './type';

export const stockadjustmentApi = {
  // staff
  createDraft: (payload: CreateDraftPayload) =>
    apiService.post('/core/v1/stock-adjustments', payload),

  updateDraft: (id: string, payload: UpdateDraftPayload) =>
    apiService.put(`/core/v1/stock-adjustments/${id}`, payload),

  submit: (id: string) =>
    apiService.post(`/core/v1/stock-adjustments/${id}/submit`, {}),

  listMine: () =>
    apiService.get('/core/v1/stock-adjustments/mine', {}),

  // atasan
  listSubmitted: () =>
    apiService.get('/core/v1/stock-adjustments/submitted', {}),

  approve: (id: string) =>
    apiService.post(`/core/v1/stock-adjustments/${id}/approve`, {}),

  reject: (id: string, payload: RejectPayload) =>
    apiService.post(`/core/v1/stock-adjustments/${id}/reject`, payload),

  optionsWarehouses: () =>
    apiService.get('/core/v1/stock-adjustments/options/warehouses'),

  optionsItems: (search?: string) =>
    apiService.get('/core/v1/stock-adjustments/options/items', {
      params: { search: search ?? '' },
    }),
};
