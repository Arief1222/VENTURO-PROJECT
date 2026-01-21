// src/features/cashier/components/CashierItemTable.tsx

import React from 'react';
import {
  Table,
  TableHead,
  TableBody,
  TableRow,
  TableCell,
  Button,
  Box,
  Typography,
  TextField,
} from '@/shared/components/venturo-ui';
import { IconPlus, IconSearch } from '@tabler/icons-react';
import type { CashierItem } from '../hooks/useCashierItems';

interface CashierItemTableProps {
  items: CashierItem[];
  onAdd: (item: CashierItem) => void;
  search?: string;
  onSearchChange?: (value: string) => void;
}

export const CashierItemTable: React.FC<CashierItemTableProps> = ({
  items,
  onAdd,
  search = '',
  onSearchChange,
}) => {
  const formatCurrency = (amount: number) =>
    amount.toLocaleString('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0,
    });

  return (
    <Box>
      {/* Search Bar */}
      {onSearchChange && (
        <Box sx={{ p: 2, borderBottom: 1, borderColor: 'divider' }}>
          <TextField
            placeholder="Search items..."
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
            fullWidth
            size="small"
            InputProps={{
              startAdornment: <IconSearch size={20} />,
            }}
          />
        </Box>
      )}

      {/* Table */}
      <Box sx={{ maxHeight: 500, overflow: 'auto' }}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Item Name</TableCell>
              <TableCell align="right">Price</TableCell>
              <TableCell align="center" width={100}>
                Action
              </TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {items.length === 0 ? (
              <TableRow>
                <TableCell colSpan={3} align="center">
                  <Typography variant="body2" color="textSecondary" sx={{ py: 4 }}>
                    No items found
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              items.map((item) => (
                <TableRow key={item.id} hover>
                  <TableCell>
                    <Typography variant="body2" fontWeight={500}>
                      {item.name}
                    </Typography>
                  </TableCell>
                  <TableCell align="right">
                    <Typography variant="body2" color="primary" fontWeight={600}>
                      {formatCurrency(item.price)}
                    </Typography>
                  </TableCell>
                  <TableCell align="center">
                    <Button
                      size="small"
                      variant="outlined"
                      startIcon={<IconPlus size={16} />}
                      onClick={() => onAdd(item)}
                    >
                      Add
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </Box>
    </Box>
  );
};