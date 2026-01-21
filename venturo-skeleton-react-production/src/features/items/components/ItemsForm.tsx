// src/features/items/components/ItemForm.tsx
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

import { useFormItems } from '../hooks/useFormItems';
import type { Item } from '@/app/api/items/type';
import ReactQuill from 'react-quill';
import { Controller } from 'react-hook-form';
import 'react-quill/dist/quill.snow.css'; // pastikan ini ada

interface ItemFormProps {
  open: boolean;
  mode: 'create' | 'edit';
  item?: Item | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const ItemForm: React.FC<ItemFormProps> = ({
  open,
  mode,
  item,
  onClose,
  onSuccess,
}) => {
  const {
    form,
    onSubmit,
    isLoadingItem,
    isSubmitting,
  } = useFormItems({
    mode,
    itemId: item?.id,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  const handleClose = () => {
    form.reset();
    onClose();
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {mode === 'create' ? 'Create New Item' : 'Edit Item'}
      </DialogTitle>

      <Form form={form} onSubmit={onSubmit}>
        <DialogContent>
          {isLoadingItem && mode === 'edit' ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
              {/* Name */}
              <FormTextField
                name="name"
                label="Item Name"
                placeholder="Enter item name"
                fullWidth
                required
                disabled={isSubmitting}
                rules={{
                  required: 'Name is required',
                  minLength: {
                    value: 2,
                    message: 'Name must be at least 2 characters',
                  },
                }}
              />

              {/* Description - Rich Text */}
              <Box>
                <label
                  style={{
                    fontWeight: 500,
                    marginBottom: 8,
                    display: 'block',
                  }}
                >
                  Description
                </label>
                <Controller
                  name="description"
                  control={form.control}
                  defaultValue=""
                  render={({ field }) => (
                    <ReactQuill
                      theme="snow"
                      value={field.value || ''}
                      onChange={field.onChange}
                      style={{ height: 200, marginBottom: 40 }}
                    />
                  )}
                />
              </Box>

              {/* Price */}
              <FormTextField
                name="price"
                type="number"
                label="Price"
                placeholder="Enter price"
                fullWidth
                required
                disabled={isSubmitting}
                InputProps={{ inputProps: { min: 0 } }}
                rules={{
                  required: 'Price is required',
                  validate: (v: string) =>
                    Number(v) > 0 || 'Price must be greater than 0',
                }}
              />
            </Box>
          )}
        </DialogContent>

        <DialogActions>
          <Button
            onClick={handleClose}
            color="inherit"
            disabled={isSubmitting}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            variant="contained"
            color="primary"
            disabled={isSubmitting}
          >
            {isSubmitting
              ? mode === 'create'
                ? 'Creating...'
                : 'Updating...'
              : mode === 'create'
              ? 'Create Item'
              : 'Update Item'}
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
