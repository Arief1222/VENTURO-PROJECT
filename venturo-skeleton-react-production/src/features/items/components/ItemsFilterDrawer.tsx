// src/features/items/components/ItemFilterDrawer.tsx
import React from 'react';
import {
  Box,
  Button,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  TextField,
  Typography,
  Drawer,
  Divider,
} from '@/shared/components/venturo-ui';
import { IconX, IconCheck } from '@tabler/icons-react';

interface ItemFilterDrawerProps {
  open: boolean;

  // filter values (number | undefined, bukan string lagi)
  minPrice: number | undefined;
  maxPrice: number | undefined;
  hasImage: boolean | undefined;

  // callbacks
  onClose: () => void;
  onMinPriceChange: (value: number | undefined) => void;
  onMaxPriceChange: (value: number | undefined) => void;
  onHasImageChange: (value: boolean | undefined) => void;
  onApply: () => void;
}

export const ItemFilterDrawer: React.FC<ItemFilterDrawerProps> = ({
  open,
  minPrice,
  maxPrice,
  hasImage,
  onClose,
  onMinPriceChange,
  onMaxPriceChange,
  onHasImageChange,
  onApply,
}) => {
  const handleApply = () => {
    onApply();
    onClose();
  };

  return (
    <Drawer
      anchor="right"
      open={open}
      onClose={onClose}
      PaperProps={{
        sx: { width: 320 },
      }}
    >
      <Box sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
        {/* Header */}
        <Box
          sx={{
            p: 2,
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
          }}
        >
          <Typography variant="h6" fontWeight={600}>
            Filter Items
          </Typography>
          <Button
            onClick={onClose}
            color="inherit"
            size="small"
            sx={{ minWidth: 'auto', p: 0.5 }}
          >
            <IconX size={20} />
          </Button>
        </Box>

        <Divider />

        {/* Filter Content */}
        <Box
          sx={{
            flex: 1,
            p: 2,
            display: 'flex',
            flexDirection: 'column',
            gap: 3,
          }}
        >
          {/* Price Range */}
          <FormControl fullWidth>
            <TextField
              label="Min Price"
              type="number"
              value={minPrice ?? ''}
              onChange={(e) => {
                const raw = e.target.value;
                if (raw === '') {
                  onMinPriceChange(undefined);
                  return;
                }
                const num = Number(raw);
                onMinPriceChange(Number.isNaN(num) ? undefined : num);
              }}
              InputProps={{ inputProps: { min: 0 } }}
              size="small"
            />
          </FormControl>

          <FormControl fullWidth>
            <TextField
              label="Max Price"
              type="number"
              value={maxPrice ?? ''}
              onChange={(e) => {
                const raw = e.target.value;
                if (raw === '') {
                  onMaxPriceChange(undefined);
                  return;
                }
                const num = Number(raw);
                onMaxPriceChange(Number.isNaN(num) ? undefined : num);
              }}
              InputProps={{ inputProps: { min: 0 } }}
              size="small"
            />
          </FormControl>

          {/* Has Image */}
          <FormControl fullWidth>
            <InputLabel>Image</InputLabel>
            <Select
              value={
                hasImage === undefined ? '' : hasImage ? 'true' : 'false'
              }
              label="Image"
              onChange={(e) => {
                const value = e.target.value;
                onHasImageChange(
                  value === '' ? undefined : value === 'true'
                );
              }}
              size="small"
            >
              <MenuItem value="">
                <em>All</em>
              </MenuItem>
              <MenuItem value="true">With Image</MenuItem>
              <MenuItem value="false">Without Image</MenuItem>
            </Select>
          </FormControl>
        </Box>

        <Divider />

        {/* Footer Actions */}
        <Box sx={{ p: 2, display: 'flex', gap: 1 }}>
          <Button
            variant="outlined"
            color="inherit"
            fullWidth
            onClick={onClose}
          >
            Cancel
          </Button>
          <Button
            variant="contained"
            color="primary"
            fullWidth
            startIcon={<IconCheck size={18} />}
            onClick={handleApply}
          >
            Apply
          </Button>
        </Box>
      </Box>
    </Drawer>
  );
};
