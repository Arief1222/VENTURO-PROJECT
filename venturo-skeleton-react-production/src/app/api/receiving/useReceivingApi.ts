import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';
import { receivingApi } from './receivingApi';
import type { Receiving, CreateReceivingData, UpdateReceivingData, ListReceivingsParams } from './type';

export const receivingKeys = {
  all: ['receivings'] as const,
  lists: () => [...receivingKeys.all, 'list'] as const,
  list: (params?: ListReceivingsParams) => [...receivingKeys.lists(), params] as const,
  details: () => [...receivingKeys.all, 'detail'] as const,
  detail: (id: string) => [...receivingKeys.details(), id] as const,
};

// LIST
export const useGetListReceivings = (
  params?: ListReceivingsParams,
  options?: Omit<UseQueryOptions<AxiosResponse<Receiving[]>, AxiosError>, 'queryKey'|'queryFn'>
) => {
  return useQuery({
    queryKey: receivingKeys.list(params),
    queryFn: () => receivingApi.listReceivings(params),
    ...options,
  });
};

// DETAIL
export const useGetReceiving = (
  id: string,
  options?: Omit<UseQueryOptions<AxiosResponse<Receiving>, AxiosError>, 'queryKey'|'queryFn'>
) => {
  return useQuery({
    queryKey: receivingKeys.detail(id),
    queryFn: () => receivingApi.getReceivingById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};

// CREATE
export const usePostReceiving = (
  options?: UseMutationOptions<AxiosResponse<Receiving>, AxiosError, CreateReceivingData>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data) => receivingApi.createReceiving(data),
    onSuccess: (res, ...args) => {
      qc.invalidateQueries({ queryKey: receivingKeys.lists() });
      options?.onSuccess?.(res, ...args);
    },
    ...options,
  });
};

// UPDATE
export const usePutReceiving = (
  options?: UseMutationOptions<AxiosResponse<Receiving>, AxiosError, { id: string; data: UpdateReceivingData }>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }) => receivingApi.updateReceiving(id, data),
    onSuccess: (res, vars, ...args) => {
      qc.invalidateQueries({ queryKey: receivingKeys.detail(vars.id) });
      qc.invalidateQueries({ queryKey: receivingKeys.lists() });
      options?.onSuccess?.(res, vars, ...args);
    },
    ...options,
  });
};

// DELETE
export const useDeleteReceiving = (
  options?: UseMutationOptions<AxiosResponse<void>, AxiosError, string>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id) => receivingApi.deleteReceiving(id),
    onSuccess: (res, id, ...args) => {
      qc.invalidateQueries({ queryKey: receivingKeys.detail(id) });
      qc.invalidateQueries({ queryKey: receivingKeys.lists() });
      options?.onSuccess?.(res, id, ...args);
    },
    ...options,
  });
};

// POST (approve)
export const usePostReceivingPost = (
  options?: UseMutationOptions<AxiosResponse<{ message: string }>, AxiosError, string>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id) => receivingApi.postReceiving(id),
    onSuccess: (res, id, ...args) => {
      qc.invalidateQueries({ queryKey: receivingKeys.detail(id) });
      qc.invalidateQueries({ queryKey: receivingKeys.lists() });
      options?.onSuccess?.(res, id, ...args);
    },
    ...options,
  });
};
