// src/features/cashier/components/PaymentInputTransfer.tsx

import React from 'react';
import { TextField, InputAdornment } from '@/shared/components/venturo-ui';
import { IconBuildingBank } from '@tabler/icons-react';

interface PaymentInputTransferProps {
  value: number;
  onChange: (value: number) => void;
}

export const PaymentInputTransfer: React.FC<PaymentInputTransferProps> = ({
  value,
  onChange,
}) => {
  return (
    <TextField
      label="Bank Transfer"
      type="number"
      value={value || ''}
      onChange={(e) => onChange(Number(e.target.value) || 0)}
      fullWidth
      inputProps={{ min: 0 }}
      InputProps={{
        startAdornment: (
          <InputAdornment position="start">
            <IconBuildingBank size={20} />
          </InputAdornment>
        ),
      }}
    />
  );
};