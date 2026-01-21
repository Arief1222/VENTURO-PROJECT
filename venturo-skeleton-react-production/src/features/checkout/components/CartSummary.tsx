// src/features/checkout/components/CartSummary.tsx

import React from 'react';
import { Box, Typography, Divider, Stack } from '@/shared/components/venturo-ui';

interface CartSummaryProps {
  subtotal: number;
  tax?: number;
  discount?: number;
  total: number;
}

export const CartSummary: React.FC<CartSummaryProps> = ({
  subtotal,
  tax = 0,
  discount = 0,
  total,
}) => {
  const formatCurrency = (amount: number) =>
    amount.toLocaleString('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0,
    });

  return (
    <Box sx={{ p: 3, bgcolor: 'grey.50', borderRadius: 2 }}>
      <Typography variant="h6" fontWeight={600} gutterBottom>
        Order Summary
      </Typography>

      <Stack spacing={2} sx={{ mt: 2 }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
          <Typography variant="body2">Subtotal</Typography>
          <Typography variant="body2" fontWeight={500}>
            {formatCurrency(subtotal)}
          </Typography>
        </Box>

        {tax > 0 && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
            <Typography variant="body2">Tax (10%)</Typography>
            <Typography variant="body2" fontWeight={500}>
              {formatCurrency(tax)}
            </Typography>
          </Box>
        )}

        {discount > 0 && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
            <Typography variant="body2" color="error">
              Discount
            </Typography>
            <Typography variant="body2" fontWeight={500} color="error">
              -{formatCurrency(discount)}
            </Typography>
          </Box>
        )}

        <Divider />

        <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
          <Typography variant="h6" fontWeight={600}>
            Total
          </Typography>
          <Typography variant="h6" fontWeight={600} color="primary">
            {formatCurrency(total)}
          </Typography>
        </Box>
      </Stack>
    </Box>
  );
};