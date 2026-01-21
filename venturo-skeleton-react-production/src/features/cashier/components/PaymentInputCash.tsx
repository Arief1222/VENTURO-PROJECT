// src/features/cashier/components/PaymentInputCash.tsx

import React from 'react';
import { TextField, InputAdornment } from '@/shared/components/venturo-ui';
import { IconCash } from '@tabler/icons-react';

interface PaymentInputCashProps {
  value: number;
  onChange: (value: number) => void;
}

export const PaymentInputCash: React.FC<PaymentInputCashProps> = ({
  value,
  onChange,
}) => {
  return (
    <TextField
      label="Cash Payment"
      type="number"
      value={value || ''}
      onChange={(e) => onChange(Number(e.target.value) || 0)}
      fullWidth
      inputProps={{ min: 0 }}
      InputProps={{
        startAdornment: (
          <InputAdornment position="start">
            <IconCash size={20} />
          </InputAdornment>
        ),
      }}
    />
  );
};