// src/features/warehouses/hooks/useFormWarehouse.ts
import { useEffect, useMemo } from 'react';
import { useForm } from 'react-hook-form';
import {
  usePostWarehouses,
  usePutWarehouses,
} from '@/app/api/warehouse/useWarehouseApi';
import type {
  Warehouse,
  CreateWarehouseData,
  UpdateWarehouseData,
} from '@/app/api/warehouse/type';
import { useToast } from '@/shared/hooks/useToast';

export type WarehouseFormMode = 'create' | 'edit';

interface UseFormWarehousesOptions {
  mode: WarehouseFormMode;
  warehouse?: Warehouse;
  onSuccess?: () => void;
}

export const useFormWarehouses = ({
  mode,
  warehouse,
  onSuccess,
}: UseFormWarehousesOptions) => {
  const toast = useToast();

  const defaultValues: CreateWarehouseData = useMemo(
    () => ({
      name: warehouse?.name ?? '',
      address: warehouse?.address ?? '',
      chief_id: warehouse?.chief_id ?? null,
      google_maps_link: warehouse?.google_maps_link ?? '',
    }),
    [warehouse],
  );

  const form = useForm<CreateWarehouseData>({
    defaultValues,
  });

  useEffect(() => {
    form.reset(defaultValues);
  }, [defaultValues, form]);

  const createMutation = usePostWarehouses({
    onSuccess: () => {
      toast.success('Warehouse created successfully!');
      onSuccess?.();
    },
    onError: (error) => {
      const message = (error.response?.data as any)?.message || 'Failed to create warehouse';
      toast.error(message);
    },
  });

  const updateMutation = usePutWarehouses({
    onSuccess: () => {
      toast.success('Warehouse updated successfully!');
      onSuccess?.();
    },
    onError: (error) => {
      const message = (error.response?.data as any)?.message || 'Failed to update warehouse';
      toast.error(message);
    },
  });

  const isSubmitting = createMutation.isPending || updateMutation.isPending;
  const isLoadingWarehouse = mode === 'edit' && !warehouse;

  const onSubmit = async (data: CreateWarehouseData) => {
    if (mode === 'create') {
      await createMutation.mutateAsync(data);
    } else if (mode === 'edit' && warehouse) {
      const payload: UpdateWarehouseData = {
        name: data.name,
        address: data.address,
        chief_id: data.chief_id,
        google_maps_link: data.google_maps_link,
      };

      await updateMutation.mutateAsync({ id: warehouse.id, data: payload });
    }
  };

  return {
    form,
    onSubmit,
    isSubmitting,
    isLoadingWarehouse,
  };
};
