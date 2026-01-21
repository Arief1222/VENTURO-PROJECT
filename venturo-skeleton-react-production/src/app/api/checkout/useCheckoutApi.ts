// src/app/api/checkout/useCheckoutApi.ts

import {
  useMutation,
  useQuery,
  useQueryClient,
  UseMutationOptions,
  UseQueryOptions,
} from '@tanstack/react-query';
import { AxiosError, AxiosResponse } from 'axios';
import { checkoutApi } from './checkoutApi';
import type {
  CreateCheckoutData,
  CheckoutResponse,
  CheckoutListParams,
} from './type';

// Query Keys
export const checkoutKeys = {
  all: ['checkout'] as const,
  lists: () => [...checkoutKeys.all, 'list'] as const,
  list: (params?: CheckoutListParams) =>
    [...checkoutKeys.lists(), params] as const,
  details: () => [...checkoutKeys.all, 'detail'] as const,
  detail: (id: string) => [...checkoutKeys.details(), id] as const,
};

// CREATE CHECKOUT
export const usePostCheckout = (
  options?: UseMutationOptions<AxiosResponse<CheckoutResponse>, AxiosError, CreateCheckoutData>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateCheckoutData) => checkoutApi.createCheckout(data),
    onSuccess: (response, ...args) => {
      queryClient.invalidateQueries({ queryKey: checkoutKeys.lists() });
      options?.onSuccess?.(response, ...args);
    },
    ...options,
  });
};

// GET CHECKOUT BY ID
export const useGetCheckout = (
  id: string,
  options?: Omit<UseQueryOptions<AxiosResponse<CheckoutResponse>, AxiosError>, 'queryKey' | 'queryFn'>
) => {
  return useQuery({
    queryKey: checkoutKeys.detail(id),
    queryFn: () => checkoutApi.getCheckoutById(id),
    enabled: !!id && (options?.enabled ?? true),
    ...options,
  });
};

// GET CHECKOUT HISTORY
export const useGetCheckoutHistory = (
  params?: CheckoutListParams,
  options?: Omit<UseQueryOptions<AxiosResponse<CheckoutResponse[]>, AxiosError>, 'queryKey' | 'queryFn'>
) => {
  return useQuery({
    queryKey: checkoutKeys.list(params),
    queryFn: () => checkoutApi.getCheckoutHistory(params),
    ...options,
  });
};

// CANCEL CHECKOUT
export const useCancelCheckout = (
  options?: UseMutationOptions<AxiosResponse<CheckoutResponse>, AxiosError, string>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => checkoutApi.cancelCheckout(id),
    onSuccess: (response, id, ...args) => {
      queryClient.invalidateQueries({ queryKey: checkoutKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: checkoutKeys.lists() });
      options?.onSuccess?.(response, id, ...args);
    },
    ...options,
  });
};

// UPDATE PAYMENT STATUS
export const useUpdatePaymentStatus = (
  options?: UseMutationOptions<AxiosResponse<CheckoutResponse>, AxiosError, { id: string; status: 'paid' | 'cancelled' }>
) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, status }) => checkoutApi.updatePaymentStatus(id, status),
    onSuccess: (response, variables, ...args) => {
      queryClient.invalidateQueries({ queryKey: checkoutKeys.detail(variables.id) });
      queryClient.invalidateQueries({ queryKey: checkoutKeys.lists() });
      options?.onSuccess?.(response, variables, ...args);
    },
    ...options,
  });
};