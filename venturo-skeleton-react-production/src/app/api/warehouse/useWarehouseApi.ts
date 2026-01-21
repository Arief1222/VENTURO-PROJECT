// src/app/api/warehouse/useWarehouseApi.ts
import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';

import { warehouseApi } from './warehouseApi';
import type {
  Warehouse,
  CreateWarehouseData,
  UpdateWarehouseData,
  ListWarehousesParams,
} from './type';

export const warehouseKeys = {
  all: ['warehouses'] as const,
  lists: () => [...warehouseKeys.all, 'list'] as const,
  list: (params?: ListWarehousesParams) => [...warehouseKeys.lists(), params] as const,
  details: () => [...warehouseKeys.all, 'detail'] as const,
  detail: (id: string) => [...warehouseKeys.details(), id] as const,
};

// CREATE
export const usePostWarehouses = (
  options?: UseMutationOptions<AxiosResponse<Warehouse>, AxiosError, CreateWarehouseData>,
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateWarehouseData) => warehouseApi.createWarehouse(data),
    onSuccess: (response, ...args) => {
      queryClient.invalidateQueries({ queryKey: warehouseKeys.lists() });
      options?.onSuccess?.(response, ...args);
    },
    ...options,
  });
};

// UPDATE
export const usePutWarehouses = (
  options?: UseMutationOptions<
    AxiosResponse<Warehouse>,
    AxiosError,
    { id: string; data: UpdateWarehouseData }
  >,
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }) => warehouseApi.updateWarehouse(id, data),
    onSuccess: (response, variables, ...args) => {
      queryClient.invalidateQueries({ queryKey: warehouseKeys.detail(variables.id) });
      queryClient.invalidateQueries({ queryKey: warehouseKeys.lists() });
      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};

// DELETE
export const useDeleteWarehouses = (
  options?: UseMutationOptions<AxiosResponse<void>, AxiosError, string>,
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => warehouseApi.deleteWarehouse(id),
    onSuccess: (response, id, ...args) => {
      queryClient.invalidateQueries({ queryKey: warehouseKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: warehouseKeys.lists() });
      options?.onSuccess?.(response, id, ...args);
    },
    ...options,
  });
};

// LIST
export const useGetListWarehouses = (
  params?: ListWarehousesParams,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Warehouse[]>, AxiosError>,
    'queryKey' | 'queryFn'
  >,
) => {
  return useQuery({
    queryKey: warehouseKeys.list(params),
    queryFn: () => warehouseApi.listWarehouses(params),
    ...options,
  });
};

// DETAIL
export const useGetWarehouse = (
  id: string,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Warehouse>, AxiosError>,
    'queryKey' | 'queryFn'
  >,
) => {
  return useQuery({
    queryKey: warehouseKeys.detail(id),
    queryFn: () => warehouseApi.getWarehouseById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};
