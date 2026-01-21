// src/features/suppliers/SuppliersPage.tsx
import React, { useState } from 'react';
import {
  Box,
  Button,
  Typography,
  Card,
  Stack,
} from '@/shared/components/venturo-ui';
import { IconPlus } from '@tabler/icons-react';

import { SuppliersTable } from './components/SupplierTable';
import { SuppliersForm } from './components/SupplierForm';
import { useTableSuppliers } from './hooks/useTableSupplier';
import type { Supplier } from '@/app/api/supplier';
import { SupplierFormMode } from './hooks/useFormSupplier';

const SuppliersPage: React.FC = () => {
  const {
    suppliers,
    isLoading,
    isError,
    error,
    isDeleting,
    handleDelete,
    refetch,
  } = useTableSuppliers();

  const [dialogOpen, setDialogOpen] = useState(false);
  const [dialogMode, setDialogMode] = useState<SupplierFormMode>('create');
  const [selectedSupplier, setSelectedSupplier] = useState<Supplier | null>(null);

  const handleCreateClick = () => {
    setDialogMode('create');
    setSelectedSupplier(null);
    setDialogOpen(true);
  };

  const handleEditClick = (supplier: Supplier) => {
    setDialogMode('edit');
    setSelectedSupplier(supplier);
    setDialogOpen(true);
  };

  const handleDialogClose = () => {
    setDialogOpen(false);
    setTimeout(() => {
      setSelectedSupplier(null);
      setDialogMode('create');
    }, 200);
  };

  const handleFormSuccess = () => {
    handleDialogClose();
    refetch();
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
            Suppliers
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Manage supplier contacts and addresses
          </Typography>
        </Box>

        <Button
          variant="contained"
          color="primary"
          startIcon={<IconPlus size={20} />}
          onClick={handleCreateClick}
          disabled={isLoading}
        >
          Add Supplier
        </Button>
      </Box>

      {/* Error Message */}
      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message || 'Failed to load suppliers'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        <SuppliersTable
          suppliers={suppliers}
          isLoading={isLoading}
          isDeleting={isDeleting}
          onEdit={handleEditClick}
          onDelete={handleDelete}
        />
      </Stack>

      <SuppliersForm
        open={dialogOpen}
        mode={dialogMode}
        supplier={selectedSupplier}
        onClose={handleDialogClose}
        onSuccess={handleFormSuccess}
      />
    </Box>
  );
};

export default SuppliersPage;
