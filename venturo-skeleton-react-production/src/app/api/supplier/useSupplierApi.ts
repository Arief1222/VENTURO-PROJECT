// src/app/api/suppliers/useSupplierApi.ts
import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';

import { supplierApi } from './supplierApi';
import type {
  Supplier,
  CreateSupplierData,
  UpdateSupplierData,
  ListSuppliersParams,
} from './type';

export const supplierKeys = {
  all: ['suppliers'] as const,
  lists: () => [...supplierKeys.all, 'list'] as const,
  list: (params?: ListSuppliersParams) => [...supplierKeys.lists(), params] as const,
  details: () => [...supplierKeys.all, 'detail'] as const,
  detail: (id: string) => [...supplierKeys.details(), id] as const,
};

/**
 * CREATE supplier
 */
export const usePostSuppliers = (
  options?: UseMutationOptions<
    AxiosResponse<Supplier>,
    AxiosError,
    CreateSupplierData
  >
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateSupplierData) => supplierApi.createSupplier(data),
    onSuccess: (response, ...args) => {
      queryClient.invalidateQueries({ queryKey: supplierKeys.lists() });
      options?.onSuccess?.(response, ...args);
    },
    ...options,
  });
};

/**
 * UPDATE supplier
 */
export const usePutSuppliers = (
  options?: UseMutationOptions<
    AxiosResponse<Supplier>,
    AxiosError,
    { id: string; data: UpdateSupplierData }
  >
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }) => supplierApi.updateSupplier(id, data),
    onSuccess: (response, variables, ...args) => {
      queryClient.invalidateQueries({
        queryKey: supplierKeys.detail(variables.id),
      });
      queryClient.invalidateQueries({ queryKey: supplierKeys.lists() });
      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};

/**
 * DELETE supplier
 */
export const useDeleteSuppliers = (
  options?: UseMutationOptions<AxiosResponse<void>, AxiosError, string>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => supplierApi.deleteSupplier(id),
    onSuccess: (response, id, ...args) => {
      queryClient.invalidateQueries({ queryKey: supplierKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: supplierKeys.lists() });
      options?.onSuccess?.(response, id, ...args);
    },
    ...options,
  });
};

/**
 * LIST suppliers
 */
export const useGetListSuppliers = (
  params?: ListSuppliersParams,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Supplier[]>, AxiosError>,
    'queryKey' | 'queryFn'
  >
) => {
  return useQuery({
    queryKey: supplierKeys.list(params),
    queryFn: () => supplierApi.listSuppliers(params),
    ...options,
  });
};

/**
 * DETAIL supplier
 */
export const useGetSupplier = (
  id: string,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Supplier>, AxiosError>,
    'queryKey' | 'queryFn'
  >
) => {
  return useQuery({
    queryKey: supplierKeys.detail(id),
    queryFn: () => supplierApi.getSupplierById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};
