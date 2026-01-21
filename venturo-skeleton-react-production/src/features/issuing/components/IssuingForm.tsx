import React from 'react';
import {
  Dialog, DialogTitle, DialogContent, DialogActions,
  Button, Box, Form, FormTextField, CircularProgress, MenuItem, Typography, IconButton,
} from '@/shared/components/venturo-ui';
import { IconPlus, IconTrash } from '@tabler/icons-react';

import type { Issuing } from '@/app/api/issuing';
import { useFormIssuings, IssuingFormMode } from '../hooks/useFormIssuing';

import { useGetListItems } from '@/app/api/items/useItemsApi';
import { useGetListWarehouses } from '@/app/api/warehouse/useWarehouseApi';

const formatMoney = (value?: number) => {
  const v = Number(value || 0);
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
  }).format(v);
};

// ambil HPP dari backend (OPSI B)
async function fetchHpp(warehouseId: string, itemId: string): Promise<number> {
  const res = await fetch(
    `/core/v1/stocks/hpp?warehouse_id=${encodeURIComponent(warehouseId)}&item_id=${encodeURIComponent(itemId)}`
  );
  const json = await res.json();
  return Number(json?.data?.hpp || 0);
}

interface IssuingFormProps {
  open: boolean;
  mode: IssuingFormMode;
  issuing: Issuing | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const IssuingForm: React.FC<IssuingFormProps> = ({
  open, mode, issuing, onClose, onSuccess,
}) => {
  const { form, onSubmit, isSubmitting, isLoadingIssuing } = useFormIssuings({
    mode,
    issuing: issuing || undefined,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  const itemsQ = useGetListItems({}, { staleTime: 5 * 60 * 1000 } as any);
  const warehousesQ = useGetListWarehouses({}, { staleTime: 5 * 60 * 1000 } as any);

  const items = (itemsQ as any)?.data?.data ?? [];
  const warehouses = (warehousesQ as any)?.data?.data ?? [];

  const isEdit = mode === 'edit';
  const warehouseId = form.watch('warehouse_id') || '';
  const lines = form.watch('items') || [];

  // ✅ ensure minimal 1 line + ada field unit_cost/total_cost
  React.useEffect(() => {
    const curr = form.getValues('items') || [];
    if (!curr.length) {
      form.setValue(
        'items',
        [{ item_id: '', qty: 1, note: null, unit_cost: 0, total_cost: 0 }],
        { shouldDirty: false }
      );
    } else {
      // patch kalau data lama belum punya unit_cost/total_cost
      const patched = curr.map((x: any) => ({
        ...x,
        unit_cost: Number(x?.unit_cost || 0),
        total_cost: Number(x?.total_cost || 0),
      }));
      form.setValue('items', patched, { shouldDirty: false });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // ✅ preview HPP: warehouse + item + qty berubah => isi unit_cost & total_cost
  React.useEffect(() => {
    let cancelled = false;

    const run = async () => {
      if (!warehouseId) {
        // kalau warehouse kosong, reset cost biar gak bingung
        for (let idx = 0; idx < lines.length; idx++) {
          form.setValue(`items.${idx}.unit_cost`, 0, { shouldDirty: true });
          form.setValue(`items.${idx}.total_cost`, 0, { shouldDirty: true });
        }
        return;
      }

      for (let idx = 0; idx < lines.length; idx++) {
        const itemId = lines[idx]?.item_id;
        const qty = Number(lines[idx]?.qty || 0);

        if (!itemId || qty <= 0) {
          form.setValue(`items.${idx}.unit_cost`, 0, { shouldDirty: true });
          form.setValue(`items.${idx}.total_cost`, 0, { shouldDirty: true });
          continue;
        }

        try {
          const hpp = await fetchHpp(warehouseId, itemId);
          if (cancelled) return;

          form.setValue(`items.${idx}.unit_cost`, hpp, { shouldDirty: true });
          form.setValue(`items.${idx}.total_cost`, qty * hpp, { shouldDirty: true });
        } catch {
          if (cancelled) return;
          form.setValue(`items.${idx}.unit_cost`, 0, { shouldDirty: true });
          form.setValue(`items.${idx}.total_cost`, 0, { shouldDirty: true });
        }
      }
    };

    run();
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [
    warehouseId,
    // supaya effect jalan saat item/qty berubah
    JSON.stringify(lines.map((x: any) => ({ item_id: x?.item_id, qty: x?.qty }))),
  ]);

  const addLine = () => {
    const curr = form.getValues('items') || [];
    form.setValue(
      'items',
      [...curr, { item_id: '', qty: 1, note: null, unit_cost: 0, total_cost: 0 }],
      { shouldDirty: true }
    );
  };

  const removeLine = (idx: number) => {
    const curr = form.getValues('items') || [];
    const next = curr.filter((_: any, i: number) => i !== idx);
    form.setValue(
      'items',
      next.length ? next : [{ item_id: '', qty: 1, note: null, unit_cost: 0, total_cost: 0 }],
      { shouldDirty: true }
    );
  };

  const handleClose = () => {
    if (isSubmitting) return;
    onClose();
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="lg" fullWidth>
      <DialogTitle>{isEdit ? 'Edit Issuing' : 'Create New Issuing'}</DialogTitle>

      <Form form={form} onSubmit={onSubmit}>
        <DialogContent>
          {isLoadingIssuing && isEdit ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
              <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 2 }}>
                <FormTextField
                  name="date"
                  label="Date"
                  placeholder="YYYY-MM-DD"
                  fullWidth
                  disabled={isSubmitting}
                  rules={{ required: 'Date is required' }}
                />

                <FormTextField
                  name="warehouse_id"
                  label="Warehouse (From)"
                  fullWidth
                  select
                  disabled={isSubmitting || (warehousesQ as any).isLoading}
                  rules={{ required: 'Warehouse is required' }}
                >
                  <MenuItem value="">
                    <em>Select warehouse</em>
                  </MenuItem>
                  {Array.isArray(warehouses) && warehouses.map((w: any) => (
                    <MenuItem key={w.id} value={w.id}>
                      {w.name || w.id}
                    </MenuItem>
                  ))}
                </FormTextField>

                <FormTextField
                  name="description"
                  label="Description"
                  placeholder="Optional notes..."
                  fullWidth
                  disabled={isSubmitting}
                />
              </Box>

              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Typography variant="h6">Items</Typography>
                <Button
                  type="button"
                  variant="outlined"
                  startIcon={<IconPlus size={18} />}
                  onClick={addLine}
                  disabled={isSubmitting}
                >
                  Add Line
                </Button>
              </Box>

              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                {lines.map((_: any, idx: number) => (
                  <Box
                    key={idx}
                    sx={{
                      display: 'grid',
                      gridTemplateColumns: '2fr 1fr 2fr 1fr',
                      gap: 2,
                      alignItems: 'center',
                    }}
                  >
                    <FormTextField
                      name={`items.${idx}.item_id`}
                      label="Item"
                      fullWidth
                      select
                      disabled={isSubmitting || (itemsQ as any).isLoading}
                      rules={{ required: 'Item is required' }}
                    >
                      <MenuItem value="">
                        <em>Select item</em>
                      </MenuItem>
                      {Array.isArray(items) && items.map((it: any) => (
                        <MenuItem key={it.id} value={it.id}>
                          {it.name || it.id}
                        </MenuItem>
                      ))}
                    </FormTextField>

                    <FormTextField
                      name={`items.${idx}.qty`}
                      label="Qty"
                      type="number"
                      fullWidth
                      disabled={isSubmitting}
                      rules={{
                        required: 'Qty is required',
                        validate: (v: any) => (Number(v) > 0 ? true : 'Qty must be > 0'),
                      }}
                    />

                    <FormTextField
                      name={`items.${idx}.note`}
                      label="Note"
                      fullWidth
                      disabled={isSubmitting}
                    />

                    {/* ✅ tampilkan preview HPP
                    <FormTextField
                      name={`items.${idx}.unit_cost`}
                      label="Unit Cost (HPP)"
                      fullWidth
                      disabled
                      value={formatMoney(Number(lines[idx]?.unit_cost || 0))}
                    />

                    <FormTextField
                      name={`items.${idx}.total_cost`}
                      label="Total Cost"
                      fullWidth
                      disabled
                      value={formatMoney(Number(lines[idx]?.total_cost || 0))}
                    /> */}

                    <IconButton type="button" onClick={() => removeLine(idx)} disabled={isSubmitting}>
                      <IconTrash size={18} />
                    </IconButton>
                  </Box>
                ))}
              </Box>
            </Box>
          )}
        </DialogContent>

        <DialogActions>
          <Button onClick={handleClose} color="inherit" disabled={isSubmitting}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" color="primary" disabled={isSubmitting}>
            {isSubmitting ? (isEdit ? 'Updating...' : 'Creating...') : (isEdit ? 'Update Issuing' : 'Create Issuing')}
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
