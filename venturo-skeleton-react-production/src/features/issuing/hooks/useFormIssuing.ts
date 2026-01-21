// hooks/useFormIssuing.ts
import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { useToast } from '@/shared/hooks/useToast';
import type { Issuing, CreateIssuingData } from '@/app/api/issuing/type';
import { usePostIssuing, usePutIssuing } from '@/app/api/issuing/useIssuingApi';

export type IssuingFormMode = 'create' | 'edit';

interface UseFormIssuingProps {
  mode: IssuingFormMode;
  issuing?: Issuing | null;
  onSuccess?: () => void;
}

export const useFormIssuings = ({ mode, issuing, onSuccess }: UseFormIssuingProps) => {
  const toast = useToast();
  const isEdit = mode === 'edit';

  const form = useForm<CreateIssuingData>({
    defaultValues: {
      date: new Date().toISOString().slice(0, 10),
      warehouse_id: '',
      description: null,
      items: [{ item_id: '', qty: 1, note: null }],
    },
  });

  const postMut = usePostIssuing();
  const putMut = usePutIssuing();
  const isSubmitting = postMut.isPending || putMut.isPending;

  useEffect(() => {
    if (isEdit && issuing) {
      form.reset({
        date: (issuing.date || '').slice(0, 10),
        warehouse_id: issuing.warehouse_from_id || '',
        description: issuing.description ?? null,
        items: issuing.items?.length
          ? issuing.items.map((it) => ({
              item_id: it.item_id,
              qty: Number(it.qty),
              note: it.note ?? null,
            }))
          : [{ item_id: '', qty: 1, note: null }],
      });
      return;
    }

    form.reset({
      date: new Date().toISOString().slice(0, 10),
      warehouse_id: '',
      description: null,
      items: [{ item_id: '', qty: 1, note: null }],
    });
  }, [isEdit, issuing, form]);

  // ✅ ini yang dipassing ke <Form onSubmit={...}> (nerima data, bukan event)
  const onSubmit = async (values: CreateIssuingData) => {
    try {
      const payload: CreateIssuingData = {
        ...values,
        items: (values.items || []).map((it) => ({
          ...it,
          qty: Number(it.qty),
        })),
      };

      if (!payload.warehouse_id) throw new Error('Warehouse is required');
      if (!payload.items?.length) throw new Error('Items is required');
      if (payload.items.some((x) => !x.item_id || x.qty <= 0)) {
        throw new Error('Each item must have item_id and qty > 0');
      }

      if (isEdit && issuing) {
        await putMut.mutateAsync({ id: issuing.id, data: payload });
        toast.success('Issuing updated successfully');
      } else {
        await postMut.mutateAsync(payload);
        toast.success('Issuing created successfully');
      }

      onSuccess?.();
    } catch (err: any) {
      toast.error(
        err?.response?.data?.message ||
          err?.response?.data?.error ||
          err?.message ||
          (isEdit ? 'Failed to update issuing' : 'Failed to create issuing')
      );
    }
  };

  return {
    form,
    onSubmit, // ✅ bukan form.handleSubmit
    isSubmitting,
    isLoadingIssuing: false,
  };
};
