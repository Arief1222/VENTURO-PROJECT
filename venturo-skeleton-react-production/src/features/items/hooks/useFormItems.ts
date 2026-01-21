// src/features/items/hooks/useFormItems.ts
import { useCallback, useEffect } from 'react';
import { useForm } from 'react-hook-form';

import {
  usePostItems,
  usePutItems,
  useGetItems,
} from '@/app/api/items/useItemsApi';
import type {
  CreateItemData,
  UpdateItemData,
} from '@/app/api/items/type';
import { useToast } from '@/shared/hooks/useToast';

interface ItemFormData {
  name: string;
  description: string;
  price: string; // string dulu, nanti di-cast ke number
}

interface UseFormItemsOptions {
  mode: 'create' | 'edit';
  itemId?: string;
  onSuccess?: () => void;
}

export const useFormItems = ({
  mode,
  itemId,
  onSuccess,
}: UseFormItemsOptions) => {
  const toast = useToast();

  // detail item buat edit
  const { data: itemData, isLoading: isLoadingItem } = useGetItems(
    itemId || '',
    {
      enabled: mode === 'edit' && !!itemId,
    }
  );

  // setup form
  const form = useForm<ItemFormData>({
    defaultValues: {
      name: '',
      description: '',
      price: '',
    },
  });

  // mutation create
  const createMutation = usePostItems({
    onSuccess: () => {
      form.reset();
      onSuccess?.();
    },
  });

  // mutation update
  const updateMutation = usePutItems({
    onSuccess: () => {
      onSuccess?.();
    },
  });

  const item = itemData?.data?.data;

  // isi form kalau mode edit
  useEffect(() => {
    if (mode === 'edit' && item) {
      form.reset({
        name: item.name || '',
        description: item.description || '',
        price:
          typeof item.price === 'number'
            ? String(item.price)
            : item.price
            ? String(item.price)
            : '',
      });
    } else if (mode === 'create') {
      form.reset({
        name: '',
        description: '',
        price: '',
      });
    }
  }, [item, mode, form]);

  // submit handler
  const onSubmit = useCallback(
    async (data: ItemFormData) => {
      try {
        const payload: CreateItemData | UpdateItemData = {
          name: data.name,
          description: data.description,
          price: Number(data.price),
        };

        if (mode === 'create') {
          await createMutation.mutateAsync(payload as CreateItemData);
          toast.success('Item created successfully!');
        } else if (mode === 'edit' && itemId) {
          await updateMutation.mutateAsync({
            id: itemId,
            data: payload as UpdateItemData,
          });
          toast.success('Item updated successfully!');
        }

        onSuccess?.();
      } catch (error: any) {
        const errorMessage =
          error?.response?.data?.message || 'An error occurred';
        toast.error(errorMessage);
        console.error('Item form submission error:', error);
      }
    },
    [mode, itemId, createMutation, updateMutation, onSuccess, toast]
  );

  return {
    form,
    onSubmit,

    isLoadingItem,
    isSubmitting:
      form.formState.isSubmitting ||
      createMutation.isPending ||
      updateMutation.isPending,

    submitError: createMutation.error || updateMutation.error,
  };
};
