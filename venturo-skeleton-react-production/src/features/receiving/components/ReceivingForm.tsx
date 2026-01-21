import React from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  Box,
  Form,
  FormTextField,
  CircularProgress,
  MenuItem,
  Typography,
  IconButton,
} from '@/shared/components/venturo-ui';
import { IconPlus, IconTrash } from '@tabler/icons-react';

import type { Receiving } from '@/app/api/receiving';
import { useFormReceivings, ReceivingFormMode } from '../hooks/useFormReceiving';

import { useGetListItems } from '@/app/api/items/useItemsApi';
import { useGetListSuppliers } from '@/app/api/supplier/useSupplierApi';
import { useGetListWarehouses } from '@/app/api/warehouse/useWarehouseApi';

interface ReceivingFormProps {
  open: boolean;
  mode: ReceivingFormMode;
  receiving: Receiving | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const ReceivingsForm: React.FC<ReceivingFormProps> = ({
  open,
  mode,
  receiving,
  onClose,
  onSuccess,
}) => {
  const { form, onSubmit, isSubmitting, isLoadingReceiving } = useFormReceivings({
    mode,
    receiving: receiving || undefined,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  const itemsQ = useGetListItems({}, { staleTime: 5 * 60 * 1000 } as any);
  const suppliersQ = useGetListSuppliers({}, { staleTime: 5 * 60 * 1000 } as any);
  const warehousesQ = useGetListWarehouses({}, { staleTime: 5 * 60 * 1000 } as any);

  const items = (itemsQ as any)?.data?.data ?? [];
  const suppliers = (suppliersQ as any)?.data?.data ?? [];
  const warehouses = (warehousesQ as any)?.data?.data ?? [];

  const isEdit = mode === 'edit';

  const handleClose = () => {
    if (isSubmitting) return;
    onClose();
  };

  const lines = form.watch('items') || [];

  const addLine = () => {
    const curr = form.getValues('items') || [];
    form.setValue(
      'items',
      [...curr, { item_id: '', qty: 1, unit_cost: 0, note: null }],
      { shouldDirty: true }
    );
  };

  const removeLine = (idx: number) => {
    const curr = form.getValues('items') || [];
    const next = curr.filter((_: any, i: number) => i !== idx);
    form.setValue(
      'items',
      next.length ? next : [{ item_id: '', qty: 1, unit_cost: 0, note: null }],
      { shouldDirty: true }
    );
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="lg" fullWidth>
      <DialogTitle>{isEdit ? 'Edit Receiving' : 'Create New Receiving'}</DialogTitle>

      <Form form={form} onSubmit={onSubmit}>
        <DialogContent>
          {isLoadingReceiving && isEdit ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
              {/* Header fields */}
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
                  label="Warehouse"
                  fullWidth
                  select
                  disabled={isSubmitting || (warehousesQ as any).isLoading}
                  rules={{ required: 'Warehouse is required' }}
                >
                  <MenuItem value="">
                    <em>Select warehouse</em>
                  </MenuItem>
                  {Array.isArray(warehouses) &&
                    warehouses.map((w: any) => (
                      <MenuItem key={w.id} value={w.id}>
                        {w.name || w.id}
                      </MenuItem>
                    ))}
                </FormTextField>

                <FormTextField
                  name="supplier_id"
                  label="Supplier"
                  fullWidth
                  select
                  disabled={isSubmitting || (suppliersQ as any).isLoading}
                >
                  <MenuItem value="">
                    <em>No supplier</em>
                  </MenuItem>
                  {Array.isArray(suppliers) &&
                    suppliers.map((s: any) => (
                      <MenuItem key={s.id} value={s.id}>
                        {s.name || s.id}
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

              {/* Items header */}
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

              {/* Items rows */}
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                {lines.map((_: any, idx: number) => {
                  const qty = Number(form.watch(`items.${idx}.qty`) || 0);
                  const unitCost = Number(form.watch(`items.${idx}.unit_cost`) || 0);
                  const total = qty * unitCost;

                  return (
                    <Box
                      key={idx}
                      sx={{
                        display: 'grid',
                        gridTemplateColumns: '2fr 0.8fr 1fr 1.5fr 1fr auto',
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
                        {Array.isArray(items) &&
                          items.map((it: any) => (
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
                        name={`items.${idx}.unit_cost`}
                        label="Unit Cost"
                        type="number"
                        fullWidth
                        disabled={isSubmitting}
                        rules={{
                          required: 'Unit cost is required',
                          validate: (v: any) =>
                            Number(v) >= 0 ? true : 'Unit cost must be >= 0',
                        }}
                      />

                      <FormTextField
                        name={`items.${idx}.note`}
                        label="Note"
                        fullWidth
                        disabled={isSubmitting}
                      />

                      <Box sx={{ display: 'flex', flexDirection: 'column' }}>
                        <Typography variant="caption" color="textSecondary">
                          Total
                        </Typography>
                        <Typography variant="body2" fontWeight={600}>
                          {Number.isFinite(total) ? total.toFixed(2) : '0.00'}
                        </Typography>
                      </Box>

                      <IconButton
                        type="button"
                        onClick={() => removeLine(idx)}
                        disabled={isSubmitting}
                      >
                        <IconTrash size={18} />
                      </IconButton>
                    </Box>
                  );
                })}
              </Box>
            </Box>
          )}
        </DialogContent>

        <DialogActions>
          <Button onClick={handleClose} color="inherit" disabled={isSubmitting}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" color="primary" disabled={isSubmitting}>
            {isSubmitting
              ? isEdit
                ? 'Updating...'
                : 'Creating...'
              : isEdit
              ? 'Update Receiving'
              : 'Create Receiving'}
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
