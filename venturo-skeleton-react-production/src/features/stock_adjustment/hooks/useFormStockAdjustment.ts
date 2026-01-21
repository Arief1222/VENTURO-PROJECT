import { useEffect, useMemo } from 'react';
import { useForm } from 'react-hook-form';
import { useToast } from '@/shared/hooks/useToast';
import { stockadjustmentApi } from '@/app/api/stock_adjustment';

export type StockAdjustmentFormValues = {
  warehouse_id: string;
  reason?: string;
  note?: string;

  item_id: string;
  stock_system: number;
  stock_physical: number;
  item_reason?: string;
  item_note?: string;
};

type Options = {
  mode: 'create' | 'edit';
  document?: any | null;
  onSuccess?: () => void;
};

export const useFormStockAdjustment = ({ mode, document, onSuccess }: Options) => {
  const toast = useToast();

  const defaultValues: StockAdjustmentFormValues = useMemo(() => {
    const it = document?.items?.[0];
    return {
      warehouse_id: document?.warehouse_id ?? '',
      reason: document?.reason ?? '',
      note: document?.note ?? '',
      item_id: it?.item_id ?? '',
      stock_system: Number(it?.stock_system ?? 0),
      stock_physical: Number(it?.stock_physical ?? 0),
      item_reason: it?.reason ?? '',
      item_note: it?.note ?? '',
    };
  }, [document]);

  const form = useForm<StockAdjustmentFormValues>({ defaultValues });

  useEffect(() => {
    form.reset(defaultValues);
  }, [defaultValues, form]);

  const onSubmit = async (v: StockAdjustmentFormValues) => {
    try {
      if (!v.warehouse_id) {
        toast.error('warehouse_id wajib diisi');
        return;
      }
      if (!v.item_id) {
        toast.error('item_id wajib diisi');
        return;
      }

      const payload = {
        warehouse_id: v.warehouse_id,
        reason: v.reason || '',
        note: v.note || '',
        items: [
          {
            item_id: v.item_id,
            stock_system: Number(v.stock_system || 0),
            stock_physical: Number(v.stock_physical || 0),
            reason: v.item_reason || '',
            note: v.item_note || '',
          },
        ],
      };

      if (mode === 'create') {
        await stockadjustmentApi.createDraft(payload as any);
        toast.success('Draft created');
      } else {
        if (!document?.id) {
          toast.error('document invalid');
          return;
        }
        await stockadjustmentApi.updateDraft(String(document.id), {
          reason: payload.reason,
          note: payload.note,
          items: payload.items,
        } as any);
        toast.success('Draft updated');
      }

      onSuccess?.();
    } catch (e: any) {
      toast.error(e?.response?.data?.message || 'Save draft failed');
      throw e;
    }
  };

  return {
    form,
    onSubmit,
    isSubmitting: form.formState.isSubmitting,
  };
};
