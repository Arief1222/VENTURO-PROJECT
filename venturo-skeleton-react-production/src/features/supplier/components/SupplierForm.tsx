// src/features/suppliers/components/SuppliersForm.tsx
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
} from '@/shared/components/venturo-ui';

import type { Supplier, CreateSupplierData } from '@/app/api/supplier/type';
import { useFormSuppliers, SupplierFormMode } from '../hooks/useFormSupplier';

interface SuppliersFormProps {
  open: boolean;
  mode: SupplierFormMode;        // 'create' | 'edit'
  supplier: Supplier | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const SuppliersForm: React.FC<SuppliersFormProps> = ({
  open,
  mode,
  supplier,
  onClose,
  onSuccess,
}) => {
  const {
    form,
    onSubmit,            // dari hook: (e?: BaseSyntheticEvent) => Promise<void>
    isSubmitting,
    isLoadingSupplier,
  } = useFormSuppliers({
    mode,
    supplier: supplier || undefined,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  const handleClose = () => {
    if (isSubmitting) return;
    form.reset();
    onClose();
  };

  const isEdit = mode === 'edit';

  // ⬇⬇ PERBAIKAN PENTING
  // Form expect: (data: CreateSupplierData) => void | Promise<void>
  // Kita terima data (biar tipe cocok), tapi kita nggak pakai,
  // karena proses submit sebenarnya sudah di-handle di hook.
  const handleFormSubmit = async (_data: CreateSupplierData) => {
    await (onSubmit as any)(); // panggil handler RIF-nya tanpa event
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {isEdit ? 'Edit Supplier' : 'Create New Supplier'}
      </DialogTitle>

      {/* ⬇ gunakan handleFormSubmit */}
      <Form form={form} onSubmit={handleFormSubmit}>
        <DialogContent>
          {isLoadingSupplier && isEdit ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
              <FormTextField
                name="name"
                label="Supplier Name"
                placeholder="Enter supplier name"
                fullWidth
                required
                disabled={isSubmitting}
                rules={{
                  required: 'Supplier name is required',
                  minLength: {
                    value: 2,
                    message: 'Name must be at least 2 characters',
                  },
                }}
              />

              <FormTextField
                name="contact_person"
                label="Contact Person"
                placeholder="Enter contact person name"
                fullWidth
                required
                disabled={isSubmitting}
                rules={{
                  required: 'Contact person is required',
                }}
              />

              <FormTextField
                name="contact_email"
                label="Contact Email"
                placeholder="Enter contact email"
                fullWidth
                disabled={isSubmitting}
                rules={{
                  pattern: {
                    value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
                    message: 'Invalid email format',
                  },
                }}
              />

              <FormTextField
                name="contact_phone"
                label="Contact Phone"
                placeholder="Enter phone number"
                fullWidth
                disabled={isSubmitting}
              />

              <FormTextField
                name="address"
                label="Address"
                placeholder="Enter address"
                fullWidth
                disabled={isSubmitting}
                multiline
                rows={3}
              />
            </Box>
          )}
        </DialogContent>

        <DialogActions>
          <Button onClick={handleClose} color="inherit" disabled={isSubmitting}>
            Cancel
          </Button>
          <Button
            type="submit"
            variant="contained"
            color="primary"
            disabled={isSubmitting}
          >
            {isSubmitting
              ? isEdit
                ? 'Updating...'
                : 'Creating...'
              : isEdit
              ? 'Update Supplier'
              : 'Create Supplier'}
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
