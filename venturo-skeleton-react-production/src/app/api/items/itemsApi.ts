// src/app/api/items/itemsApi.ts
import { apiService } from '@/app/services/apiService';
import type {
  Item,
  CreateItemData,
  UpdateItemData,
  ListItemsParams,
} from './type';

export type UploadDetailResponse = {
  message: string;
  detail_file_url: string;
};

export const itemApi = {
  createItem: (data: CreateItemData) =>
    apiService.post<Item>('/core/v1/items', data),

  listItems: (params?: ListItemsParams) =>
    apiService.get<Item[]>('/core/v1/items', params || {}),

  getItemById: (id: string) =>
    apiService.get<Item>(`/core/v1/items/${id}`),

  updateItem: (id: string, data: UpdateItemData) =>
    apiService.put<Item>(`/core/v1/items/${id}`, data),

  deleteItem: (id: string) =>
    apiService.delete<void>(`/core/v1/items/${id}`),

  uploadItemImage: (id: string, file: File) => {
    const formData = new FormData();
    formData.append('image', file);

    // ⬇⬇ PAKAI post, BUKAN postFormData
    return apiService.post<Item>(
      `/core/v1/items/${id}/image`,
      formData,
    );
  },

  uploadItemDetail: (id: string, file: File) => {
    const formData = new FormData();
    formData.append('file', file);

    // ⬇⬇ PAKAI post, BUKAN postFormData
    return apiService.post<UploadDetailResponse>(
      `/core/v1/items/${id}/detail-file`,
      formData,
    );
  },
};
