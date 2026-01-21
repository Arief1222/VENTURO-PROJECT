// src/features/cashier/components/CashierCartSummary.tsx

import React from 'react';
import { Box, Button, Typography, Divider, Stack } from '@/shared/components/venturo-ui';

interface CashierCartSummaryProps {
  total: number;
  paid: number;
  onPay: () => void;
  isPaying?: boolean;
}

export const CashierCartSummary: React.FC<CashierCartSummaryProps> = ({
  total,
  paid,
  onPay,
  isPaying = false,
}) => {
  const change = paid - total;
  const isValid = paid >= total && total > 0;

  const formatCurrency = (amount: number) =>
    amount.toLocaleString('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0,
    });

  return (
    <Box sx={{ p: 3, bgcolor: 'grey.50', borderRadius: 2 }}>
      <Typography variant="h6" fontWeight={600} gutterBottom>
        Payment Summary
      </Typography>

      <Stack spacing={2} sx={{ mt: 2 }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
          <Typography variant="body2">Total Belanja</Typography>
          <Typography variant="body2" fontWeight={600}>
            {formatCurrency(total)}
          </Typography>
        </Box>

        <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
          <Typography variant="body2">Dibayar</Typography>
          <Typography variant="body2" fontWeight={600} color="primary">
            {formatCurrency(paid)}
          </Typography>
        </Box>

        <Divider />

        {paid >= total && total > 0 && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
            <Typography variant="h6" fontWeight={600}>
              Kembalian
            </Typography>
            <Typography variant="h6" fontWeight={600} color="success.main">
              {formatCurrency(change)}
            </Typography>
          </Box>
        )}

        {paid < total && total > 0 && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
            <Typography variant="body2" color="error">
              Kurang Bayar
            </Typography>
            <Typography variant="body2" fontWeight={600} color="error">
              {formatCurrency(total - paid)}
            </Typography>
          </Box>
        )}
      </Stack>

      <Button
        variant="contained"
        color="primary"
        fullWidth
        size="large"
        onClick={onPay}
        disabled={!isValid || isPaying}
        sx={{ mt: 3 }}
      >
        {isPaying ? 'Processing...' : 'Process Payment'}
      </Button>
    </Box>
  );
};