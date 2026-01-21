// src/features/warehouse/WarehousePage.tsx
import React, { useState } from 'react';
import {
  Box,
  Button,
  Typography,
  Card,
  Stack,
  TextField,
} from '@/shared/components/venturo-ui';
import { IconPlus } from '@tabler/icons-react';

import { WarehousesTable } from './components/WarehouseTable';
import { WarehousesForm } from './components/WarehouseForm';
import { useTableWarehouses } from './hooks/useTableWarehouse';

import { useBoolean, usePermission } from '@/shared/hooks';
import { PERMISSIONS } from '@/app/constants/permission';
import type { Warehouse } from '@/app/api/warehouse/type';

const WarehousePage: React.FC = () => {
  const {
    warehouses,
    isLoading,
    isError,
    error,
    isDeleting,

    search,

    handleSearch,
    handleDelete,
  } = useTableWarehouses();

  const { hasPermission } = usePermission();
  const canCreate = hasPermission(PERMISSIONS.WAREHOUSE_CREATE);
  const canEdit = hasPermission(PERMISSIONS.WAREHOUSE_EDIT);
  const canDelete = hasPermission(PERMISSIONS.WAREHOUSE_DELETE);

  const dialog = useBoolean();

  const [dialogState, setDialogState] = useState<{
    mode: 'create' | 'edit';
    warehouse: Warehouse | null;
  }>({
    mode: 'create',
    warehouse: null,
  });

  const handleCreateClick = () => {
    setDialogState({ mode: 'create', warehouse: null });
    dialog.setTrue();
  };

  const handleEditClick = (warehouse: Warehouse) => {
    setDialogState({ mode: 'edit', warehouse });
    dialog.setTrue();
  };

  const handleDialogClose = () => {
    dialog.setFalse();
    setTimeout(() => {
      setDialogState({ mode: 'create', warehouse: null });
    }, 300);
  };

  const handleSuccess = () => {
    handleDialogClose();
  };

  return (
    <Box sx={{ p: 3 }}>
      {/* Header */}
      <Box
        sx={{
          mb: 3,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <Box>
          <Typography
            variant="h4"
            component="h1"
            fontWeight={600}
            gutterBottom
          >
            Warehouses Management
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Manage warehouses, chiefs, and locations
          </Typography>
        </Box>
        {canCreate && (
          <Button
            variant="contained"
            color="primary"
            startIcon={<IconPlus size={20} />}
            onClick={handleCreateClick}
            disabled={isLoading}
          >
            Add Warehouse
          </Button>
        )}
      </Box>

      {/* Error Message */}
      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message || 'An error occurred while loading warehouses'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        {/* Search simple */}
        <Box sx={{ maxWidth: 320 }}>
          <TextField
            label="Search warehouse"
            placeholder="Search by name..."
            fullWidth
            value={search}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
              handleSearch(e.target.value)
            }
          />
        </Box>

        {/* Table */}
        <WarehousesTable
          warehouses={warehouses}
          isLoading={isLoading}
          isDeleting={isDeleting}
          onEdit={canEdit ? handleEditClick : () => {}}
          onDelete={canDelete ? handleDelete : () => {}}
        />
      </Stack>

      {/* Dialog form */}
      <WarehousesForm
        open={dialog.value}
        mode={dialogState.mode}
        warehouse={dialogState.warehouse}
        onClose={handleDialogClose}
        onSuccess={handleSuccess}
      />
    </Box>
  );
};

export default WarehousePage;
