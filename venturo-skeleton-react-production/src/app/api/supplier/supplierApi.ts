// src/app/api/suppliers/supplierApi.ts
import { apiService } from '@/app/services/apiService';
import type {
  Supplier,
  CreateSupplierData,
  UpdateSupplierData,
  ListSuppliersParams,
} from './type';

export const supplierApi = {
  // CREATE
  createSupplier: (data: CreateSupplierData) =>
    apiService.post<Supplier>('/core/v1/suppliers', data),

  // LIST → array Supplier
  listSuppliers: (params?: ListSuppliersParams) =>
    apiService.get<Supplier[]>('/core/v1/suppliers', params || {}),

  // DETAIL
  getSupplierById: (id: string) =>
    apiService.get<Supplier>(`/core/v1/suppliers/${id}`),

  // UPDATE
  updateSupplier: (id: string, data: UpdateSupplierData) =>
    apiService.put<Supplier>(`/core/v1/suppliers/${id}`, data),

  // DELETE
  deleteSupplier: (id: string) =>
    apiService.delete<void>(`/core/v1/suppliers/${id}`),
};
