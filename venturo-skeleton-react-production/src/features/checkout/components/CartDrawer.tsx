// src/features/checkout/components/CartDrawer.tsx

import React from 'react';
import {
  Drawer,
  Box,
  Typography,
  IconButton,
  Button,
  Stack,
  TextField,
} from '@/shared/components/venturo-ui';
import { IconX, IconTrash, IconMinus, IconPlus } from '@tabler/icons-react';

interface CartItem {
  itemId: string;
  name: string;
  price: number;
  qty: number;
  image_url?: string | null;
}

interface CartDrawerProps {
  open: boolean;
  cart: CartItem[];
  onClose: () => void;
  onUpdateQty: (itemId: string, qty: number) => void;
  onRemoveItem: (itemId: string) => void;
  onCheckout: () => void;
}

export const CartDrawer: React.FC<CartDrawerProps> = ({
  open,
  cart,
  onClose,
  onUpdateQty,
  onRemoveItem,
  onCheckout,
}) => {
  const formatCurrency = (amount: number) =>
    amount.toLocaleString('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0,
    });

  const getTotalPrice = () =>
    cart.reduce((sum, item) => sum + item.price * item.qty, 0);

  const getTotalItems = () => cart.reduce((sum, item) => sum + item.qty, 0);

  return (
    <Drawer anchor="right" open={open} onClose={onClose}>
      <Box sx={{ width: 400, height: '100%', display: 'flex', flexDirection: 'column' }}>
        {/* Header */}
        <Box
          sx={{
            p: 2,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            borderBottom: 1,
            borderColor: 'divider',
          }}
        >
          <Typography variant="h6" fontWeight={600}>
            Cart ({getTotalItems()} items)
          </Typography>
          <IconButton onClick={onClose} size="small">
            <IconX size={20} />
          </IconButton>
        </Box>

        {/* Cart Items */}
        <Box sx={{ flexGrow: 1, overflowY: 'auto', p: 2 }}>
          {cart.length === 0 ? (
            <Box
              sx={{
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center',
                height: '100%',
                gap: 2,
              }}
            >
              <Typography variant="body1" color="textSecondary">
                Your cart is empty
              </Typography>
            </Box>
          ) : (
            <Stack spacing={2}>
              {cart.map((item) => (
                <Box
                  key={item.itemId}
                  sx={{
                    p: 2,
                    border: 1,
                    borderColor: 'divider',
                    borderRadius: 1,
                  }}
                >
                  <Box sx={{ display: 'flex', gap: 2 }}>
                    {/* Image */}
                    {item.image_url && (
                      <Box
                        sx={{
                          width: 60,
                          height: 60,
                          borderRadius: 1,
                          overflow: 'hidden',
                          flexShrink: 0,
                          bgcolor: 'grey.200',
                        }}
                      >
                        <img
                          src={item.image_url}
                          alt={item.name}
                          style={{
                            width: '100%',
                            height: '100%',
                            objectFit: 'cover',
                          }}
                        />
                      </Box>
                    )}

                    {/* Info */}
                    <Box sx={{ flexGrow: 1 }}>
                      <Typography variant="body1" fontWeight={600}>
                        {item.name}
                      </Typography>
                      <Typography variant="body2" color="primary" fontWeight={600}>
                        {formatCurrency(item.price)}
                      </Typography>

                      {/* Quantity Controls */}
                      <Box
                        sx={{
                          display: 'flex',
                          alignItems: 'center',
                          gap: 1,
                          mt: 1,
                        }}
                      >
                        <IconButton
                          size="small"
                          onClick={() =>
                            onUpdateQty(item.itemId, Math.max(1, item.qty - 1))
                          }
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
                              onUpdateQty(item.itemId, val);
                            }
                          }}
                          size="small"
                          inputProps={{ min: 1, max: 999 }}
                          sx={{ width: 60 }}
                        />

                        <IconButton
                          size="small"
                          onClick={() => onUpdateQty(item.itemId, item.qty + 1)}
                        >
                          <IconPlus size={16} />
                        </IconButton>

                        <IconButton
                          size="small"
                          color="error"
                          onClick={() => onRemoveItem(item.itemId)}
                          sx={{ ml: 'auto' }}
                        >
                          <IconTrash size={16} />
                        </IconButton>
                      </Box>
                    </Box>
                  </Box>

                  {/* Subtotal */}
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
                    <Typography variant="body2" fontWeight={600}>
                      {formatCurrency(item.price * item.qty)}
                    </Typography>
                  </Box>
                </Box>
              ))}
            </Stack>
          )}
        </Box>

        {/* Footer */}
        {cart.length > 0 && (
          <Box
            sx={{
              p: 2,
              borderTop: 1,
              borderColor: 'divider',
              bgcolor: 'grey.50',
            }}
          >
            <Box
              sx={{
                display: 'flex',
                justifyContent: 'space-between',
                mb: 2,
              }}
            >
              <Typography variant="h6" fontWeight={600}>
                Total
              </Typography>
              <Typography variant="h6" fontWeight={600} color="primary">
                {formatCurrency(getTotalPrice())}
              </Typography>
            </Box>

            <Button
              variant="contained"
              color="primary"
              fullWidth
              size="large"
              onClick={onCheckout}
            >
              Proceed to Checkout
            </Button>
          </Box>
        )}
      </Box>
    </Drawer>
  );
};

export default CartDrawer;