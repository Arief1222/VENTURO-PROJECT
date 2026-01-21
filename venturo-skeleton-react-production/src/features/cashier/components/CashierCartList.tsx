// src/features/cashier/components/CashierCartList.tsx

import React from 'react';
import {
  Box,
  Typography,
  IconButton,
  TextField,
  Stack,
} from '@/shared/components/venturo-ui';
import { IconTrash, IconMinus, IconPlus } from '@tabler/icons-react';
import type { CartItem } from '../hooks/useCashierCart';

interface CashierCartListProps {
  items: CartItem[];
  onUpdateQty: (id: number, qty: number) => void;
  onRemove: (id: number) => void;
}

export const CashierCartList: React.FC<CashierCartListProps> = ({
  items,
  onUpdateQty,
  onRemove,
}) => {
  const formatCurrency = (amount: number) =>
    amount.toLocaleString('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0,
    });

  if (items.length === 0) {
    return (
      <Box
        sx={{
          p: 4,
          textAlign: 'center',
          bgcolor: 'grey.50',
          borderRadius: 1,
        }}
      >
        <Typography variant="body2" color="textSecondary">
          No items in cart
        </Typography>
      </Box>
    );
  }

  return (
    <Stack spacing={2}>
      {items.map((item) => (
        <Box
          key={item.id}
          sx={{
            p: 2,
            border: 1,
            borderColor: 'divider',
            borderRadius: 1,
            bgcolor: 'background.paper',
          }}
        >
          <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
            <Typography variant="body2" fontWeight={600}>
              {item.name}
            </Typography>
            <IconButton
              size="small"
              color="error"
              onClick={() => onRemove(item.id)}
            >
              <IconTrash size={16} />
            </IconButton>
          </Box>

          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <Typography variant="body2" color="textSecondary">
              {formatCurrency(item.price)}
            </Typography>

            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              <IconButton
                size="small"
                onClick={() => onUpdateQty(item.id, Math.max(1, item.qty - 1))}
                disabled={item.qty <= 1}
              >
                <IconMinus size={16} />
              </IconButton>

              <TextField
                type="number"
                value={item.qty}
                onChange={(e) => {
                  const val = parseInt(e.target.value, 10);
                  if (!isNaN(val) && val >= 1) {
                    onUpdateQty(item.id, val);
                  }
                }}
                size="small"
                inputProps={{ min: 1, max: 999 }}
                sx={{ width: 60 }}
              />

              <IconButton
                size="small"
                onClick={() => onUpdateQty(item.id, item.qty + 1)}
              >
                <IconPlus size={16} />
              </IconButton>
            </Box>
          </Box>

          <Box
            sx={{
              display: 'flex',
              justifyContent: 'space-between',
              mt: 1,
              pt: 1,
              borderTop: 1,
              borderColor: 'divider',
            }}
          >
            <Typography variant="body2" color="textSecondary">
              Subtotal
            </Typography>
            <Typography variant="body2" fontWeight={600} color="primary">
              {formatCurrency(item.price * item.qty)}
            </Typography>
          </Box>
        </Box>
      ))}
    </Stack>
  );
};