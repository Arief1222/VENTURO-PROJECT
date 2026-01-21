// src/app/api/items/useItemsApi.ts
import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';
import { itemApi, UploadDetailResponse } from './itemsApi';
import type {
  Item,
  CreateItemData,
  UpdateItemData,
  ListItemsParams,
} from './type';

export interface UploadItemImageData {
  id: string;
  file: File;
}

/** Item API React Query hooks */

export const itemKeys = {
  all: ['items'] as const,
  lists: () => [...itemKeys.all, 'list'] as const,
  list: (params?: ListItemsParams) => [...itemKeys.lists(), params] as const,
  details: () => [...itemKeys.all, 'detail'] as const,
  detail: (id: string) => [...itemKeys.details(), id] as const,
};

// CREATE
export const usePostItems = (
  options?: UseMutationOptions<AxiosResponse<Item>, AxiosError, CreateItemData>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateItemData) => itemApi.createItem(data),
    onSuccess: (response, ...args) => {
      // refresh list
      queryClient.invalidateQueries({ queryKey: itemKeys.lists() });
      options?.onSuccess?.(response, ...args);
    },
    ...options,
  });
};

// UPDATE
export const usePutItems = (
  options?: UseMutationOptions<
    AxiosResponse<Item>,
    AxiosError,
    { id: string; data: UpdateItemData }
  >
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }) => itemApi.updateItem(id, data),
    onSuccess: (response, variables, ...args) => {
      queryClient.invalidateQueries({
        queryKey: itemKeys.detail(variables.id),
      });
      queryClient.invalidateQueries({ queryKey: itemKeys.lists() });
      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};

// DELETE  ✅  (ini yg tadi hilang)
export const useDeleteItems = (
  options?: UseMutationOptions<AxiosResponse<void>, AxiosError, string>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => itemApi.deleteItem(id),
    onSuccess: (response, id, ...args) => {
      queryClient.invalidateQueries({ queryKey: itemKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: itemKeys.lists() });
      options?.onSuccess?.(response, id, ...args);
    },
    ...options,
  });
};

// LIST  (endpoint kamu sekarang balikannya array Item[])
export const useGetListItems = (
  params?: ListItemsParams,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Item[]>, AxiosError>,
    'queryKey' | 'queryFn'
  >
) => {
  return useQuery({
    queryKey: itemKeys.list(params),
    queryFn: () => itemApi.listItems(params),
    ...options,
  });
};

// DETAIL
export const useGetItems = (
  id: string,
  options?: Omit<
    UseQueryOptions<AxiosResponse<Item>, AxiosError>,
    'queryKey' | 'queryFn'
  >
) => {
  return useQuery({
    queryKey: itemKeys.detail(id),
    queryFn: () => itemApi.getItemById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};

// UPLOAD IMAGE  ✅  (ini juga harus di‑export)
export const usePostItemImage = (
  options?: UseMutationOptions<
    AxiosResponse<Item>,
    AxiosError,
    UploadItemImageData
  >
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, file }) => itemApi.uploadItemImage(id, file),
    onSuccess: (response, variables, ...args) => {
      // refresh detail + list
      queryClient.invalidateQueries({
        queryKey: itemKeys.detail(variables.id),
      });
      queryClient.invalidateQueries({ queryKey: itemKeys.lists() });
      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};

export const usePostItemDetail = (
  options?: UseMutationOptions<
    AxiosResponse<UploadDetailResponse>,
    AxiosError,
    { id: string; file: File }
  >
) => {
  const queryClient = useQueryClient();

  return useMutation<
    AxiosResponse<UploadDetailResponse>,
    AxiosError,
    { id: string; file: File }
  >({
    mutationFn: ({ id, file }) => itemApi.uploadItemDetail(id, file),
    onSuccess: (res, vars, ...args) => {
      // refresh list & detail
      queryClient.invalidateQueries({ queryKey: itemKeys.lists() });
      queryClient.invalidateQueries({ queryKey: itemKeys.detail(vars.id) });
      options?.onSuccess?.(res, vars, ...args);
    },
    ...options,
  });
};