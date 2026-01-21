import React, { useEffect, useState } from 'react';
import { Box, Button, Typography, Card, Stack, TextField } from '@/shared/components/venturo-ui';
import { IconPlus } from '@tabler/icons-react';
import { useBoolean } from '@/shared/hooks';

import { useTableStockAdjustment } from './hooks/useTableStockAdjustment';
import { StockAdjustmentTable } from './components/StockAdjustmentTable';
import { StockAdjustmentForm } from './components/StockAdjustmentForm';

const StockAdjustmentPage: React.FC = () => {
  const {
    rows,
    isLoading,
    isSubmitting,
    isError,
    error,
    search,
    handleSearch,
    refetch,
    handleSubmit,
  } = useTableStockAdjustment();

  const createDialog = useBoolean();
  const editDialog = useBoolean();
  const [selected, setSelected] = useState<any | null>(null);

  useEffect(() => {
    refetch();
  }, [refetch]);

  const handleEdit = (row: any) => {
    setSelected(row);
    editDialog.setTrue();
  };

  return (
    <Box sx={{ p: 3 }}>
      <Box sx={{ mb: 3, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Box>
          <Typography variant="h4" component="h1" fontWeight={600} gutterBottom>
            Stock Adjustment
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Buat draft → submit → tunggu approve/reject
          </Typography>
        </Box>

        <Button
          variant="contained"
          color="primary"
          startIcon={<IconPlus size={20} />}
          onClick={createDialog.setTrue}
          disabled={isLoading}
        >
          Create Draft
        </Button>
      </Box>

      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message || 'Failed to load'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        <Box sx={{ maxWidth: 320 }}>
          <TextField
            label="Search code"
            placeholder="SA-..."
            fullWidth
            value={search}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => handleSearch(e.target.value)}
          />
        </Box>

        <StockAdjustmentTable
          rows={rows}
          loading={isLoading}
          isSubmitting={isSubmitting}
          onEdit={handleEdit}
          onSubmit={handleSubmit}
        />
      </Stack>

      {/* Create */}
      <StockAdjustmentForm
        open={createDialog.value}
        mode="create"
        onClose={createDialog.setFalse}
        onSuccess={refetch}
      />

      {/* Edit */}
      <StockAdjustmentForm
        open={editDialog.value}
        mode="edit"
        document={selected}
        onClose={() => {
          editDialog.setFalse();
          setTimeout(() => setSelected(null), 150);
        }}
        onSuccess={refetch}
      />
    </Box>
  );
};

export default StockAdjustmentPage;
