import React from 'react';
import {
  Dialog, DialogTitle, DialogContent, DialogActions,
  Button, Box, Form, FormTextField, CircularProgress,
  TextField, MenuItem,
} from '@/shared/components/venturo-ui';
import { Controller } from 'react-hook-form';

import { useFormStockAdjustment } from '../hooks/useFormStockAdjustment';
import { useStockAdjustmentOptions } from '../hooks/useStockAdjustmentOptions';

type Props = {
  open: boolean;
  mode: 'create' | 'edit';
  document?: any | null;
  onClose: () => void;
  onSuccess: () => void;
};

export const StockAdjustmentForm: React.FC<Props> = ({
  open, mode, document, onClose, onSuccess,
}) => {
  const { form, onSubmit, isSubmitting } = useFormStockAdjustment({
    mode,
    document,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  const { warehouses, items, loading } = useStockAdjustmentOptions();

  const handleClose = () => {
    if (isSubmitting) return;
    form.reset();
    onClose();
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {mode === 'create' ? 'Create Stock Adjustment Draft' : 'Edit Draft'}
      </DialogTitle>

      <Form form={form} onSubmit={onSubmit}>
        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>

            {/* ✅ Warehouse dropdown */}
            <Controller
              name="warehouse_id"
              control={form.control}
              rules={{ required: 'warehouse wajib dipilih' }}
              render={({ field, fieldState }) => (
                <TextField
                  {...field}
                  select
                  label="Warehouse"
                  fullWidth
                  disabled={isSubmitting || loading}
                  error={!!fieldState.error}
                  helperText={fieldState.error?.message}
                >
                  <MenuItem value="" disabled>
                    {loading ? 'Loading...' : 'Pilih warehouse'}
                  </MenuItem>
                  {warehouses.map((w) => (
                    <MenuItem key={w.id} value={w.id}>
                      {w.name}
                    </MenuItem>
                  ))}
                </TextField>
              )}
            />

            <FormTextField name="reason" label="Reason" fullWidth disabled={isSubmitting} />
            <FormTextField name="note" label="Note" fullWidth disabled={isSubmitting} />

            <Box sx={{ mt: 1, fontWeight: 700 }}>Item (sementara 1 item)</Box>

            {/* ✅ Item dropdown */}
            <Controller
              name="item_id"
              control={form.control}
              rules={{ required: 'item wajib dipilih' }}
              render={({ field, fieldState }) => (
                <TextField
                  {...field}
                  select
                  label="Item"
                  fullWidth
                  disabled={isSubmitting || loading}
                  error={!!fieldState.error}
                  helperText={fieldState.error?.message}
                >
                  <MenuItem value="" disabled>
                    {loading ? 'Loading...' : 'Pilih item'}
                  </MenuItem>
                  {items.map((it) => (
                    <MenuItem key={it.id} value={it.id}>
                      {it.name}
                    </MenuItem>
                  ))}
                </TextField>
              )}
            />

            <FormTextField name="stock_system" label="Stock System" type="number" fullWidth disabled={isSubmitting} />
            <FormTextField name="stock_physical" label="Stock Physical" type="number" fullWidth disabled={isSubmitting} />
            <FormTextField name="item_reason" label="Item Reason" fullWidth disabled={isSubmitting} />
            <FormTextField name="item_note" label="Item Note" fullWidth disabled={isSubmitting} />

            {isSubmitting && (
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, py: 1 }}>
                <CircularProgress size={18} />
                <span>Saving...</span>
              </Box>
            )}
          </Box>
        </DialogContent>

        <DialogActions>
          <Button onClick={handleClose} color="inherit" disabled={isSubmitting}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" disabled={isSubmitting}>
            Save
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
