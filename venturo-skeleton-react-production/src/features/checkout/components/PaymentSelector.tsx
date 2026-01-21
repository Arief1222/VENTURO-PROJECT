// src/features/checkout/components/PaymentSelector.tsx

import React from 'react';
import {
  Box,
  Typography,
  Card,
  Stack,
} from '@/shared/components/venturo-ui';
import {
  IconCreditCard,
  IconCash,
  IconBuildingBank,
  IconWallet,
  IconCheck,
} from '@tabler/icons-react';

interface PaymentMethod {
  id: string;
  name: string;
  description: string;
  icon: React.ReactNode;
}

interface PaymentSelectorProps {
  value: string;
  onChange: (value: string) => void;
}

const paymentMethods: PaymentMethod[] = [
  {
    id: 'cash',
    name: 'Cash',
    description: 'Bayar tunai di tempat',
    icon: <IconCash size={24} />,
  },
  {
    id: 'credit_card',
    name: 'Credit Card',
    description: 'Visa, Mastercard, dll',
    icon: <IconCreditCard size={24} />,
  },
  {
    id: 'bank_transfer',
    name: 'Bank Transfer',
    description: 'Transfer manual ke rekening',
    icon: <IconBuildingBank size={24} />,
  },
  {
    id: 'e_wallet',
    name: 'E-Wallet',
    description: 'GoPay, OVO, Dana, dll',
    icon: <IconWallet size={24} />,
  },
];

export const PaymentSelector: React.FC<PaymentSelectorProps> = ({
  value,
  onChange,
}) => {
  return (
    <Box>
      <Typography variant="h6" fontWeight={600} gutterBottom>
        Payment Method
      </Typography>

      <Stack spacing={2} sx={{ mt: 2 }}>
        {paymentMethods.map((method) => {
          const isSelected = value === method.id;
          
          return (
            <Card
              key={method.id}
              onClick={() => onChange(method.id)}
              sx={{
                p: 2,
                cursor: 'pointer',
                border: 2,
                borderColor: isSelected ? 'primary.main' : 'divider',
                bgcolor: isSelected ? 'primary.50' : 'transparent',
                transition: 'all 0.2s',
                '&:hover': {
                  borderColor: 'primary.main',
                  bgcolor: isSelected ? 'primary.50' : 'grey.50',
                },
                position: 'relative',
              }}
            >
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                {/* Icon */}
                <Box
                  sx={{
                    color: isSelected ? 'primary.main' : 'text.secondary',
                    display: 'flex',
                    alignItems: 'center',
                  }}
                >
                  {method.icon}
                </Box>

                {/* Content */}
                <Box sx={{ flexGrow: 1 }}>
                  <Typography
                    variant="body1"
                    fontWeight={600}
                    color={isSelected ? 'primary.main' : 'text.primary'}
                  >
                    {method.name}
                  </Typography>
                  <Typography variant="body2" color="textSecondary">
                    {method.description}
                  </Typography>
                </Box>

                {/* Selected Indicator */}
                {isSelected && (
                  <Box
                    sx={{
                      width: 24,
                      height: 24,
                      borderRadius: '50%',
                      bgcolor: 'primary.main',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      color: 'white',
                    }}
                  >
                    <IconCheck size={16} stroke={3} />
                  </Box>
                )}
              </Box>
            </Card>
          );
        })}
      </Stack>
    </Box>
  );
};