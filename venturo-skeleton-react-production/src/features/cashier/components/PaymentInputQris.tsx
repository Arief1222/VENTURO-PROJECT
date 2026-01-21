// src/features/cashier/components/PaymentInputQris.tsx

import React from 'react';
import { TextField, InputAdornment } from '@/shared/components/venturo-ui';
import { IconQrcode } from '@tabler/icons-react';

interface PaymentInputQRISProps {
  value: number;
  onChange: (value: number) => void;
}

export const PaymentInputQRIS: React.FC<PaymentInputQRISProps> = ({
  value,
  onChange,
}) => {
  return (
    <TextField
      label="QRIS Payment"
      type="number"
      value={value || ''}
      onChange={(e) => onChange(Number(e.target.value) || 0)}
      fullWidth
      inputProps={{ min: 0 }}
      InputProps={{
        startAdornment: (
          <InputAdornment position="start">
            <IconQrcode size={20} />
          </InputAdornment>
        ),
      }}
    />
  );
};