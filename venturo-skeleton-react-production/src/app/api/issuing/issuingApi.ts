import { apiService } from '@/app/services/apiService';
import type {
  Issuing,
  CreateIssuingData,
  UpdateIssuingData,
  ListIssuingsParams,
} from './type';

export const issuingApi = {
  createIssuing: (data: CreateIssuingData) =>
    apiService.post<Issuing>('/core/v1/issuings', data),

  listIssuings: (params?: ListIssuingsParams) =>
    apiService.get<Issuing[]>('/core/v1/issuings', params || {}),

  getIssuingById: (id: string) =>
    apiService.get<Issuing>(`/core/v1/issuings/${id}`),

  updateIssuing: (id: string, data: UpdateIssuingData) =>
    apiService.put<Issuing>(`/core/v1/issuings/${id}`, data),

  deleteIssuing: (id: string) =>
    apiService.delete<void>(`/core/v1/issuings/${id}`),

  

  postIssuing: (id: string) =>
    apiService.post<{ message: string }>(`/core/v1/issuings/${id}/post`, {}),
};
