import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';
import { issuingApi } from './issuingApi';
import type { Issuing, CreateIssuingData, UpdateIssuingData, ListIssuingsParams } from './type';

export const issuingKeys = {
  all: ['issuings'] as const,
  lists: () => [...issuingKeys.all, 'list'] as const,
  list: (params?: ListIssuingsParams) => [...issuingKeys.lists(), params] as const,
  details: () => [...issuingKeys.all, 'detail'] as const,
  detail: (id: string) => [...issuingKeys.details(), id] as const,
};

export const useGetListIssuings = (
  params?: ListIssuingsParams,
  options?: Omit<UseQueryOptions<AxiosResponse<Issuing[]>, AxiosError>, 'queryKey'|'queryFn'>
) => {
  return useQuery({
    queryKey: issuingKeys.list(params),
    queryFn: () => issuingApi.listIssuings(params),
    ...options,
  });
};

export const useGetIssuing = (
  id: string,
  options?: Omit<UseQueryOptions<AxiosResponse<Issuing>, AxiosError>, 'queryKey'|'queryFn'>
) => {
  return useQuery({
    queryKey: issuingKeys.detail(id),
    queryFn: () => issuingApi.getIssuingById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};

export const usePostIssuing = (
  options?: UseMutationOptions<AxiosResponse<Issuing>, AxiosError, CreateIssuingData>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data) => issuingApi.createIssuing(data),
    onSuccess: (res, ...args) => {
      qc.invalidateQueries({ queryKey: issuingKeys.lists() });
      options?.onSuccess?.(res, ...args);
    },
    ...options,
  });
};

export const usePutIssuing = (
  options?: UseMutationOptions<AxiosResponse<Issuing>, AxiosError, { id: string; data: UpdateIssuingData }>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }) => issuingApi.updateIssuing(id, data),
    onSuccess: (res, vars, ...args) => {
      qc.invalidateQueries({ queryKey: issuingKeys.detail(vars.id) });
      qc.invalidateQueries({ queryKey: issuingKeys.lists() });
      options?.onSuccess?.(res, vars, ...args);
    },
    ...options,
  });
};



export const useDeleteIssuing = (
  options?: UseMutationOptions<AxiosResponse<void>, AxiosError, string>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id) => issuingApi.deleteIssuing(id),
    onSuccess: (res, id, ...args) => {
      qc.invalidateQueries({ queryKey: issuingKeys.detail(id) });
      qc.invalidateQueries({ queryKey: issuingKeys.lists() });
      options?.onSuccess?.(res, id, ...args);
    },
    ...options,
  });
};

export const usePostIssuingPost = (
  options?: UseMutationOptions<AxiosResponse<{ message: string }>, AxiosError, string>
) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id) => issuingApi.postIssuing(id),
    onSuccess: (res, id, ...args) => {
      qc.invalidateQueries({ queryKey: issuingKeys.detail(id) });
      qc.invalidateQueries({ queryKey: issuingKeys.lists() });
      options?.onSuccess?.(res, id, ...args);
    },
    ...options,
  });
};
