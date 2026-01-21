// src/app/api/warehouse/warehouseApi.ts
import { apiService } from '@/app/services/apiService';
import type {
  Warehouse,
  CreateWarehouseData,
  UpdateWarehouseData,
  ListWarehousesParams,
} from './type';

export const warehouseApi = {
  createWarehouse: (data: CreateWarehouseData) =>
    apiService.post<Warehouse>('/core/v1/warehouses', data),

  listWarehouses: (params?: ListWarehousesParams) =>
    apiService.get<Warehouse[]>('/core/v1/warehouses', params || {}),

  getWarehouseById: (id: string) =>
    apiService.get<Warehouse>(`/core/v1/warehouses/${id}`),

  updateWarehouse: (id: string, data: UpdateWarehouseData) =>
    apiService.put<Warehouse>(`/core/v1/warehouses/${id}`, data),

  deleteWarehouse: (id: string) =>
    apiService.delete<void>(`/core/v1/warehouses/${id}`),
};
