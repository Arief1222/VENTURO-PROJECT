// src/features/items/components/ItemFilters.tsx
import React from 'react';
import {
  Box,
  Button,
  TextField,
  Typography,
  Stack,
} from '@/shared/components/venturo-ui';
import { IconFilter, IconRefresh } from '@tabler/icons-react';

interface ItemFiltersProps {
  search: string;
  minPrice: number | undefined;
  maxPrice: number | undefined;
  hasImage: boolean | undefined;

  onSearchChange: (value: string) => void;
  onFilterClick: () => void;
  onReset: () => void;
}

export const ItemFilters: React.FC<ItemFiltersProps> = ({
  search,
  minPrice,
  maxPrice,
  hasImage, // kalau nanti mau ditampilkan di sini juga
  onSearchChange,
  onFilterClick,
  onReset,
}) => {
  return (
    <Box
      sx={{
        p: 2,
        borderRadius: 2,
        border: (theme) => `1px solid ${theme.palette.divider}`,
        display: 'flex',
        flexDirection: 'column',
        gap: 2,
      }}
    >
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        spacing={2}
        alignItems={{ xs: 'stretch', sm: 'center' }}
      >
        {/* Search */}
        <TextField
          label="Search by name or description"
          variant="outlined"
          size="small"
          fullWidth
          value={search}
          onChange={(e) => onSearchChange(e.target.value)}
        />

        {/* Ringkasan filter (opsional) */}
        <Box sx={{ flex: 1 }}>
          {(minPrice != null || maxPrice != null || hasImage !== undefined) && (
            <Typography variant="caption" color="textSecondary">
              Active filters:&nbsp;
              {minPrice != null && `Min: ${minPrice}  `}
              {maxPrice != null && `Max: ${maxPrice}  `}
              {hasImage !== undefined &&
                (hasImage ? 'With image' : 'Without image')}
            </Typography>
          )}
        </Box>

        {/* Actions */}
        <Stack direction="row" spacing={1}>
          <Button
            variant="outlined"
            color="inherit"
            startIcon={<IconRefresh size={18} />}
            onClick={onReset}
          >
            Reset
          </Button>
          <Button
            variant="contained"
            color="primary"
            startIcon={<IconFilter size={18} />}
            onClick={onFilterClick}
          >
            Filters
          </Button>
        </Stack>
      </Stack>
    </Box>
  );
};
