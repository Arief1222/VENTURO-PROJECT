import React, { useEffect } from 'react';
import { Box, Typography, Card, Stack, TextField } from '@/shared/components/venturo-ui';

import { useTableStockAdjustmentApproval } from './hooks/useTableStockAdjustmentApproval';
import { StockAdjustmentApprovalTable } from './components/StockAdjustmentApprovalTable';

const StockAdjustmentApprovalPage: React.FC = () => {
  const { rows, isLoading, isActing, isError, error, search, handleSearch, refetch, approve, reject } =
    useTableStockAdjustmentApproval();

  useEffect(() => {
    refetch();
  }, [refetch]);

  return (
    <Box sx={{ p: 3 }}>
      <Box sx={{ mb: 3 }}>
        <Typography variant="h4" component="h1" fontWeight={600} gutterBottom>
          Stock Adjustment Approval
        </Typography>
        <Typography variant="body2" color="textSecondary">
          Dokumen SUBMITTED menunggu approve/reject
        </Typography>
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

        <StockAdjustmentApprovalTable
          rows={rows}
          loading={isLoading}
          isActing={isActing}
          onApprove={approve}
          onReject={reject}
        />
      </Stack>
    </Box>
  );
};

export default StockAdjustmentApprovalPage;
