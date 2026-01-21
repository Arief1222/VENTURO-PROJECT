// src/features/warehouse/components/WarehouseForm.tsx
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
  MenuItem, // dipakai untuk option dropdown
} from '@/shared/components/venturo-ui';

import type { Warehouse, CreateWarehouseData } from '@/app/api/warehouse/type';
import { useFormWarehouses, WarehouseFormMode } from '../hooks/useFormWarehouse';

// ⬇️ SESUAIKAN nama hook & path ini dengan project kamu
// misal kamu sudah punya hook untuk list user:
import { useGetListUsers } from '@/app/api/user/useUserApi';

interface WarehousesFormProps {
  open: boolean;
  mode: WarehouseFormMode; // 'create' | 'edit'
  warehouse: Warehouse | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const WarehousesForm: React.FC<WarehousesFormProps> = ({
  open,
  mode,
  warehouse,
  onClose,
  onSuccess,
}) => {
  const {
    form,
    onSubmit,
    isSubmitting,
    isLoadingWarehouse,
  } = useFormWarehouses({
    mode,
    warehouse: warehouse || undefined,
    onSuccess: () => {
      onSuccess();
      onClose();
    },
  });

  // ===== Ambil data user untuk dropdown chief =====
  const {
    data: usersResp,
    isLoading: isLoadingUsers,
  } = useGetListUsers(
    {}, // params kalau ada filter / pagination bisa ditambah di sini
    {
      staleTime: 5 * 60 * 1000,
    },
  );

  // Normalisasi hasil query jadi array "users" yang aman
  let users: any[] = [];

  if (Array.isArray(usersResp)) {
    // kasus: data langsung array user
    users = usersResp;
  } else if (usersResp && Array.isArray((usersResp as any).data)) {
    // kasus: AxiosResponse<User[]>
    users = (usersResp as any).data;
  } else if (
    usersResp &&
    (usersResp as any).data &&
    Array.isArray((usersResp as any).data.data)
  ) {
    // kasus: AxiosResponse<{ data: User[] }>
    users = (usersResp as any).data.data;
  }

  const handleClose = () => {
    if (isSubmitting) return;
    form.reset();
    onClose();
  };

  const isEdit = mode === 'edit';

  // Form venturo-ui expect: (data: CreateWarehouseData) => void | Promise<void>
  const handleFormSubmit = async (data: CreateWarehouseData) => {
    await onSubmit(data);
  };

  return (
    <Dialog open={open} onClose={handleClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {isEdit ? 'Edit Warehouse' : 'Create New Warehouse'}
      </DialogTitle>

      <Form form={form} onSubmit={handleFormSubmit}>
        <DialogContent>
          {isLoadingWarehouse && isEdit ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
              {/* Name */}
              <FormTextField
                name="name"
                label="Warehouse Name"
                placeholder="Enter warehouse name"
                fullWidth
                required
                disabled={isSubmitting}
                rules={{
                  required: 'Warehouse name is required',
                  minLength: {
                    value: 2,
                    message: 'Name must be at least 2 characters',
                  },
                }}
              />

              {/* Address */}
              <FormTextField
                name="address"
                label="Address"
                placeholder="Enter address"
                fullWidth
                disabled={isSubmitting}
                multiline
                rows={3}
              />

              {/* Chief: dropdown dari users */}
              <FormTextField
                name="chief_id"
                label="Chief"
                placeholder="Select chief"
                fullWidth
                select
                disabled={isSubmitting || isLoadingUsers}
              >
                {/* opsi kosong */}
                <MenuItem value="">
                  <em>No chief</em>
                </MenuItem>

                {Array.isArray(users) &&
                  users.map((u: any) => (
                    <MenuItem key={u.id} value={u.id}>
                      {u.name || u.full_name || u.username || u.email || u.id}
                    </MenuItem>
                  ))}
              </FormTextField>

              {/* Google Maps link */}
              <FormTextField
                name="google_maps_link"
                label="Google Maps Link"
                placeholder="Paste Google Maps URL"
                fullWidth
                disabled={isSubmitting}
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
              ? 'Update Warehouse'
              : 'Create Warehouse'}
          </Button>
        </DialogActions>
      </Form>
    </Dialog>
  );
};
