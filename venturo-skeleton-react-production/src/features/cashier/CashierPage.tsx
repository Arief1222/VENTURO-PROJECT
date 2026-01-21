// src/features/cashier/CashierPage.tsx

import React, { useState } from 'react';
import { Box, Typography, Card, Stack } from '@/shared/components/venturo-ui';
import { useCashierItems } from './hooks/useCashierItems';
import { useCashierCart } from './hooks/useCashierCart';
import { useCashierCheckout } from './hooks/useCashierCheckout';
import { useToast } from '@/shared/hooks/useToast';

import { CashierItemTable } from './components/CashierItemTable';
import { CashierCartList } from './components/CashierCartList';
import { CashierCartSummary } from './components/CashierCartSummary';
import { PaymentInputCash } from './components/PaymentInputCash';
import { PaymentInputQRIS } from './components/PaymentInputQris';
import { PaymentInputTransfer } from './components/PaymentInputTransfer';

const CashierPage: React.FC = () => {
  const toast = useToast();
  const { data: items = [], isLoading } = useCashierItems();
  const cart = useCashierCart();
  const payMutation = useCashierCheckout();

  const [search, setSearch] = useState('');
  const [cash, setCash] = useState(0);
  const [qris, setQris] = useState(0);
  const [transfer, setTransfer] = useState(0);

  const totalPaid = cash + qris + transfer;

  // Filter items based on search
  const filteredItems = items.filter((item) =>
    item.name.toLowerCase().includes(search.toLowerCase())
  );

  const handlePay = async () => {
    if (cart.cart.length === 0) {
      toast.warning('Cart is empty');
      return;
    }

    if (totalPaid < cart.total) {
      toast.error('Insufficient payment');
      return;
    }

    try {
      const payments = [
        { method: 'cash', amount: cash },
        { method: 'qris', amount: qris },
        { method: 'transfer', amount: transfer },
      ].filter((p) => p.amount > 0);

      for (const p of payments) {
        await payMutation.mutateAsync({
          checkout_id: 'TEMP_CHECKOUT_ID',
          method: p.method,
          amount: p.amount,
        });
      }

      toast.success('Payment successful!');
      
      // Reset
      setCash(0);
      setQris(0);
      setTransfer(0);
      cart.clearCart();
      
    } catch (error) {
      toast.error('Payment failed');
    }
  };

  return (
    <Box sx={{ p: 3 }}>
      {/* Header */}
      <Box sx={{ mb: 3 }}>
        <Typography variant="h4" fontWeight={600} gutterBottom>
          Cashier
        </Typography>
        <Typography variant="body2" color="textSecondary">
          Point of Sale System
        </Typography>
      </Box>

      <Box
        sx={{
          display: 'flex',
          gap: 3,
          flexDirection: { xs: 'column', md: 'row' },
        }}
      >
        {/* Left Side - Items */}
        <Box sx={{ flex: '1 1 58%' }}>
          <Card>
            <Box sx={{ p: 2, borderBottom: 1, borderColor: 'divider' }}>
              <Typography variant="h6" fontWeight={600}>
                Available Items
              </Typography>
            </Box>
            <CashierItemTable
              items={filteredItems}
              onAdd={cart.addItem}
              search={search}
              onSearchChange={setSearch}
            />
          </Card>
        </Box>

        {/* Right Side - Cart & Payment */}
        <Box sx={{ flex: '1 1 42%' }}>
          <Stack spacing={2}>
            {/* Cart Items */}
            <Card sx={{ p: 2 }}>
              <Typography variant="h6" fontWeight={600} gutterBottom>
                Cart ({cart.cart.length} items)
              </Typography>
              <Box sx={{ maxHeight: 300, overflow: 'auto', mt: 2 }}>
                <CashierCartList
                  items={cart.cart}
                  onUpdateQty={cart.updateQty}
                  onRemove={cart.removeItem}
                />
              </Box>
            </Card>

            {/* Payment Methods */}
            <Card sx={{ p: 2 }}>
              <Typography variant="h6" fontWeight={600} gutterBottom>
                Payment Methods
              </Typography>
              <Stack spacing={2} sx={{ mt: 2 }}>
                <PaymentInputCash value={cash} onChange={setCash} />
                <PaymentInputQRIS value={qris} onChange={setQris} />
                <PaymentInputTransfer value={transfer} onChange={setTransfer} />
              </Stack>
            </Card>

            {/* Summary */}
            <CashierCartSummary
              total={cart.total}
              paid={totalPaid}
              onPay={handlePay}
              isPaying={payMutation.isPending}
            />
          </Stack>
        </Box>
      </Box>
    </Box>
  );
};

export default CashierPage;