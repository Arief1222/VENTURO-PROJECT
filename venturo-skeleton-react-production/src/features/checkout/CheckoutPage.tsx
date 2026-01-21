// src/features/checkout/CheckoutPage.tsx

import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Typography,
  Card,
  Stack,
  TextField,
} from '@/shared/components/venturo-ui';
import { IconArrowLeft, IconShoppingCart } from '@tabler/icons-react';
import { useNavigate } from 'react-router-dom';
import { useCart } from '@/features/items/hooks/useCart';
import { CartSummary } from './components/CartSummary';
import { PaymentSelector } from './components/PaymentSelector';
import { CartDrawer } from './components/CartDrawer';
import { useBoolean } from '@/shared/hooks';
import { useToast } from '@/shared/hooks/useToast';
import { usePostCheckout } from '@/app/api/checkout';


const CheckoutPage: React.FC = () => {
  const navigate = useNavigate();
  const toast = useToast();
  const {
    cart,
    removeFromCart,
    updateQuantity,
    clearCart,
    getTotalPrice,
  } = useCart();

  // ✅ Debug: Log cart saat component mount
  useEffect(() => {
    console.log('🛒 CheckoutPage - Cart:', cart);
    console.log('📦 CheckoutPage - Total items:', cart.length);
    console.log('💰 CheckoutPage - Total price:', getTotalPrice());
    
    // Cek localStorage juga
    const savedCart = localStorage.getItem('venturo_cart');
    console.log('💾 localStorage cart:', savedCart);
  }, [cart]);

  const [paymentMethod, setPaymentMethod] = useState('cash');
  const [notes, setNotes] = useState('');
  const cartDrawer = useBoolean();


  const checkoutMutation = usePostCheckout({
    onSuccess: (response) => {
      toast.success('Order berhasil dibuat!');
      console.log('Checkout success:', response.data);
      clearCart();
      navigate(`/orders/${response.data.checkout_id}`);
    },
    onError: (error: any) => {
      const message = error?.response?.data?.message || 'Checkout gagal';
      toast.error(message);
    },
  });

  const handleCheckout = () => {
    if (cart.length === 0) {
      toast.warning('Cart is empty');
      return;
    }

    const totalAmount = getTotalPrice();

    const checkoutData = {
      payment_method: paymentMethod,
      items: cart.map((item) => ({
        item_id: parseInt(item.itemId),
        name: item.name,
        price: item.price,
        qty: item.qty,
      })),
      payments: [
        {
          method: paymentMethod,
          amount: totalAmount,
        },
      ],
    };

    checkoutMutation.mutate(checkoutData);
  };

  const subtotal = getTotalPrice();
  const tax = subtotal * 0.1;
  const total = subtotal + tax;

  // Empty State
  if (cart.length === 0) {
    return (
      <Box
        sx={{
          p: 3,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          minHeight: '60vh',
          gap: 3,
        }}
      >
        <IconShoppingCart size={64} stroke={1.5} color="#ccc" />
        <Typography variant="h5" color="textSecondary">
          Your cart is empty
        </Typography>
        <Button variant="contained" onClick={() => navigate('/items')}>
          Continue Shopping
        </Button>
      </Box>
    );
  }

  return (
    <Box sx={{ p: 3 }}>
      {/* Header */}
      <Box sx={{ mb: 3 }}>
        <Button
          startIcon={<IconArrowLeft size={20} />}
          onClick={() => navigate('/items')}
          sx={{ mb: 2 }}
        >
          Back to Products
        </Button>

        <Typography variant="h4" fontWeight={600} gutterBottom>
          Checkout
        </Typography>
        <Typography variant="body2" color="textSecondary">
          Complete your purchase
        </Typography>
      </Box>

      {/* Main Layout with Flexbox */}
      <Box
        sx={{
          display: 'flex',
          gap: 3,
          flexDirection: { xs: 'column', md: 'row' },
        }}
      >
        {/* Left Column - Payment & Items */}
        <Box sx={{ flex: '1 1 65%' }}>
          <Stack spacing={3}>
            {/* Payment Method */}
            <Card sx={{ p: 3 }}>
              <PaymentSelector
                value={paymentMethod}
                onChange={setPaymentMethod}
              />
            </Card>

            {/* Order Items */}
            <Card sx={{ p: 3 }}>
              <Box
                sx={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  mb: 2,
                }}
              >
                <Typography variant="h6" fontWeight={600}>
                  Order Items ({cart.length})
                </Typography>
                <Button
                  size="small"
                  variant="outlined"
                  onClick={cartDrawer.setTrue}
                >
                  Edit Cart
                </Button>
              </Box>

              <Stack spacing={2}>
                {cart.map((item) => (
                  <Box
                    key={item.itemId}
                    sx={{
                      p: 2,
                      border: 1,
                      borderColor: 'divider',
                      borderRadius: 1,
                      display: 'flex',
                      gap: 2,
                    }}
                  >
                    {item.image_url && (
                      <Box
                        sx={{
                          width: 80,
                          height: 80,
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

                    <Box sx={{ flexGrow: 1 }}>
                      <Typography variant="body1" fontWeight={600}>
                        {item.name}
                      </Typography>
                      <Typography variant="body2" color="textSecondary">
                        Qty: {item.qty}
                      </Typography>
                      <Typography
                        variant="body2"
                        color="primary"
                        fontWeight={600}
                      >
                        {item.price.toLocaleString('id-ID', {
                          style: 'currency',
                          currency: 'IDR',
                          maximumFractionDigits: 0,
                        })}
                      </Typography>
                    </Box>

                    <Typography variant="body1" fontWeight={600}>
                      {(item.price * item.qty).toLocaleString('id-ID', {
                        style: 'currency',
                        currency: 'IDR',
                        maximumFractionDigits: 0,
                      })}
                    </Typography>
                  </Box>
                ))}
              </Stack>
            </Card>

            {/* Notes */}
            <Card sx={{ p: 3 }}>
              <Typography variant="h6" fontWeight={600} gutterBottom>
                Order Notes (Optional)
              </Typography>
              <TextField
                fullWidth
                multiline
                rows={4}
                placeholder="Add any special instructions..."
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
              />
            </Card>
          </Stack>
        </Box>

        {/* Right Column - Summary */}
        <Box sx={{ flex: '1 1 35%' }}>
          <Box sx={{ position: 'sticky', top: 24 }}>
            <CartSummary subtotal={subtotal} tax={tax} total={total} />

            <Button
              variant="contained"
              color="primary"
              fullWidth
              size="large"
              onClick={handleCheckout}
              disabled={checkoutMutation.isPending}
              sx={{ mt: 2 }}
            >
              {checkoutMutation.isPending ? 'Processing...' : 'Place Order'}
            </Button>
          </Box>
        </Box>
      </Box>

      {/* Cart Drawer */}
      <CartDrawer
        open={cartDrawer.value}
        cart={cart}
        onClose={cartDrawer.setFalse}
        onUpdateQty={updateQuantity}
        onRemoveItem={removeFromCart}
        onCheckout={() => {
          cartDrawer.setFalse();
        }}
      />
    </Box>
  );
};

export default CheckoutPage;