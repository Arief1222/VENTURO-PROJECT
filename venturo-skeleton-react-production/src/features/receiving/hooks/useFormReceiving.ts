import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { usePostReceiving, usePutReceiving } from '@/app/api/receiving';
import type { Receiving, CreateReceivingData } from '@/app/api/receiving';
import { useToast } from '@/shared/hooks/useToast';

export type ReceivingFormMode = 'create' | 'edit';

interface UseFormReceivingProps {
  mode: ReceivingFormMode;
  receiving?: Receiving | null;
  onSuccess?: () => void;
}

export const useFormReceivings = ({ mode, receiving, onSuccess }: UseFormReceivingProps) => {
  const toast = useToast();

  const form = useForm<CreateReceivingData>({
    defaultValues: {
      date: new Date().toISOString().slice(0, 10),
      warehouse_id: '',
      supplier_id: null,
      description: null,
      items: [{ item_id: '', qty: 1, unit_cost: 0, note: null }],
    },
  });

  const isEdit = mode === 'edit';

  const postMutation = usePostReceiving();
  const putMutation = usePutReceiving();

  const isSubmitting = postMutation.isPending || putMutation.isPending;

  useEffect(() => {
    if (isEdit && receiving) {
      form.reset({
        date: (receiving.date || '').slice(0, 10),
        warehouse_id: receiving.warehouse_to_id || '',
        supplier_id: receiving.supplier_id ?? null,
        description: receiving.description ?? null,
        items: receiving.items?.length
          ? receiving.items.map((it) => ({
              item_id: it.item_id,
              qty: Number(it.qty),
              unit_cost: Number((it as any).unit_cost ?? 0), // ✅ penting
              note: it.note ?? null,
            }))
          : [{ item_id: '', qty: 1, unit_cost: 0, note: null }],
      });
      return;
    }

    form.reset({
      date: new Date().toISOString().slice(0, 10),
      warehouse_id: '',
      supplier_id: null,
      description: null,
      items: [{ item_id: '', qty: 1, unit_cost: 0, note: null }], // ✅ jangan lupa
    });
  }, [isEdit, receiving, form]);

  // ✅ INI yang dikasih ke <Form onSubmit={...}> (menerima data, bukan event)
  const onSubmit = async (values: CreateReceivingData) => {
    try {
      const payload: CreateReceivingData = {
        ...values,
        items: (values.items || []).map((it) => ({
          ...it,
          qty: Number(it.qty),
          unit_cost: Number(it.unit_cost),
        })),
      };

      if (payload.items.some((x) => Number(x.unit_cost) <= 0)) {
        throw new Error('Unit cost is required');
      }

      if (isEdit && receiving?.id) {
        await putMutation.mutateAsync({ id: receiving.id, data: payload });
        toast.success('Receiving updated successfully');
      } else {
        await postMutation.mutateAsync(payload);
        toast.success('Receiving created successfully');
      }

      onSuccess?.();
    } catch (err: any) {
      const msg =
        err?.response?.data?.message ||
        err?.response?.data?.error ||
        err?.message ||
        (isEdit ? 'Failed to update receiving' : 'Failed to create receiving');

      toast.error(msg);
      console.error('Receiving form error:', err);
    }
  };

  return {
    form,
    onSubmit, 
    isSubmitting,
    isLoadingReceiving: false,
  };
};
