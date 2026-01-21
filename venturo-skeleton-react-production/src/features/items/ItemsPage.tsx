// src/features/items/ItemsPage.tsx
import React, { useState } from 'react';
import {
  Box,
  Button,
  Typography,
  Card,
  Stack,
  TextField,
} from '@/shared/components/venturo-ui';
import { IconPlus, IconShoppingCart } from '@tabler/icons-react';
import { useToast } from '@/shared/hooks/useToast';
import { ItemTable } from './components/ItemsTable';
import { ItemForm } from './components/ItemsForm';
import { ItemFilters } from './components/ItemsFilters';
import { ItemFilterDrawer } from './components/ItemsFilterDrawer';
import { ItemsImageUploadModal } from './components/ItemsImageUploadModal';
import { ItemsDetailUploadModal } from './components/ItemsDetailUploadModal';
import{ useNavigate } from 'react-router-dom'; 

import { useTableItems } from './hooks/useTableItems';
import { useBoolean, usePermission } from '@/shared/hooks';
import { PERMISSIONS } from '@/app/constants/permission';
import {
  usePostItemImage,
  usePostItemDetail,
} from '@/app/api/items/useItemsApi';
import type { Item } from '@/app/api/items/type';
import { useCart } from './hooks/useCart';

// =======================
// Helpers URL gambar & PDF
// =======================
const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:3000';

const getImageUrl = (path?: string | null) => {
  if (!path) return '';
  if (path.startsWith('http')) return path;
  return `${API_BASE_URL}${path}`;
};

const getDetailUrl = (path?: string | null) => {
  if (!path) return '';
  if (path.startsWith('http')) return path;
  return `${API_BASE_URL}${path}`;
};

// =======================
// Component utama
// =======================
const ItemsPage: React.FC = () => {
  const navigate = useNavigate();
  const toast = useToast();
  const {
    items,
    meta,

    // state
    isLoading,
    isError,
    error,
    isDeleting,

    // filters state
    search,
    minPrice,
    maxPrice,
    hasImage,

    // handlers
    handlePageChange,
    handleLimitChange,
    handleSearch,
    handleMinPriceFilter,
    handleMaxPriceFilter,
    handleHasImageFilter,
    handleDelete,
    handleReset,
  } = useTableItems();

  // Permission checks
  const { hasPermission } = usePermission();
  const canCreate = hasPermission(PERMISSIONS.ITEMS_CREATE);
  const canEdit = hasPermission(PERMISSIONS.ITEMS_EDIT);
  const canDelete = hasPermission(PERMISSIONS.ITEMS_DELETE);

  // kalau user TIDAK punya create / edit / delete → hanya READ (card view)
  const isReadOnlyView = !canCreate && !canEdit && !canDelete;

  // ========= Cart Hook (untuk read-only mode) ========= 
  const {
    cart,
    quantities,
    addToCart,
    getTotalItems,
    handleQuantityChange,
  } = useCart();

  // dialog create / edit
  const itemDialog = useBoolean();
  const filterDrawer = useBoolean();

  const [dialogState, setDialogState] = useState<{
    mode: 'create' | 'edit';
    item: Item | null;
  }>({
    mode: 'create',
    item: null,
  });

  // ========= Upload Image =========
  const uploadDialog = useBoolean();
  const [selectedItem, setSelectedItem] = useState<Item | null>(null);

  const uploadMutation = usePostItemImage({
    onSuccess: () => {
      toast.success('Image berhasil di‑update');
      uploadDialog.setFalse();
      setSelectedItem(null);
    },
    onError: (err: any) => {
      const msg =
        err?.response?.data?.message || 'Gagal upload image';
      toast.error(msg);
    },
  });

  const handleOpenUpload = (item: Item) => {
    setSelectedItem(item);
    uploadDialog.setTrue();
  };

  const handleUpload = (file: File) => {
    if (!selectedItem) return;
    uploadMutation.mutate({ id: selectedItem.id, file });
  };

  // ========= Upload Detail PDF =========
  const uploadDetailDialog = useBoolean();
  const [detailItem, setDetailItem] = useState<Item | null>(null);

  const uploadDetailMutation = usePostItemDetail({
    onSuccess: () => {
      toast.success('Detail produk (PDF) berhasil di‑update');
      uploadDetailDialog.setFalse();
      setDetailItem(null);
    },
    onError: (err: any) => {
      const msg =
        err?.response?.data?.message || 'Gagal upload detail PDF';
      toast.error(msg);
    },
  });

  const handleOpenUploadDetail = (item: Item) => {
    setDetailItem(item);
    uploadDetailDialog.setTrue();
  };

  const handleUploadDetail = (file: File) => {
    if (!detailItem) return;
    uploadDetailMutation.mutate({ id: detailItem.id, file });
  };

  // ========= Handlers form item =========
  const handleCreateClick = () => {
    setDialogState({ mode: 'create', item: null });
    itemDialog.setTrue();
  };

  const handleEditClick = (item: Item) => {
    setDialogState({ mode: 'edit', item });
    itemDialog.setTrue();
  };

  const handleDialogClose = () => {
    itemDialog.setFalse();
    setTimeout(() => {
      setDialogState({ mode: 'create', item: null });
    }, 300);
  };

  const handleSuccess = () => {
    handleDialogClose();
  };

  // ========= Checkout Handler =========
// Di ItemsPage.tsx
const handleCheckout = () => {
  console.log('🛒 Current cart:', cart); // ✅ Debug
  console.log('📦 Total items:', getTotalItems()); // ✅ Debug
  
  if (cart.length === 0) {
    toast.warning('Cart is empty');
    return;
  }
  
  navigate('/checkout');
};
  // =====================================================================
  // 🟦 MODE READ ONLY (user biasa) – card view + cart
  // =====================================================================
  if (isReadOnlyView) {
    return (
      <Box sx={{ p: 3, pb: 10 }}>
        {/* Header */}
        <Box sx={{ textAlign: 'center', mb: 4 }}>
          <Typography variant="h4" fontWeight={700}>
            Our Products
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Showing {items.length} products
          </Typography>
        </Box>

        {/* Filters */}
        <Box sx={{ mb: 3 }}>
          <ItemFilters
            search={search}
            minPrice={minPrice}
            maxPrice={maxPrice}
            hasImage={hasImage}
            onSearchChange={handleSearch}
            onFilterClick={filterDrawer.setTrue}
            onReset={handleReset}
          />
        </Box>

        {/* Grid Cards */}
        <Box
          sx={{
            display: 'flex',
            flexWrap: 'wrap',
            gap: 3,
          }}
        >
          {items.map((item) => {
            const imgSrc = getImageUrl(item.image_url);
            const plainDesc = (item.description || '').replace(/<[^>]+>/g, '');
            const descPreview =
              plainDesc.length > 200
                ? `${plainDesc.slice(0, 200)}…`
                : plainDesc;

            const currentQty = quantities[item.id] ?? 1;

            return (
              <Card
                key={item.id}
                sx={{
                  flexBasis: { xs: '100%', sm: '48%', md: '32%' },
                  display: 'flex',
                  flexDirection: 'column',
                  borderRadius: 2,
                  overflow: 'hidden',
                }}
              >
                {/* Gambar */}
                {imgSrc ? (
                  <Box sx={{ width: '100%', height: 180, overflow: 'hidden', bgcolor: 'grey.200' }}>
                    <img
                      src={imgSrc}
                      alt={item.name}
                      loading="lazy"
                      style={{
                        width: '100%',
                        height: '100%',
                        objectFit: 'cover',
                        display: 'block',
                      }}
                    />
                  </Box>
                ) : (
                  <Box
                    sx={{
                      width: '100%',
                      height: 180,
                      bgcolor: 'grey.200',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                    }}
                  >
                    <Typography variant="body2" color="textSecondary">
                      No Image
                    </Typography>
                  </Box>
                )}

                {/* Isi card */}
                <Box
                  sx={{
                    p: 2,
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 1.5,
                    flexGrow: 1,
                  }}
                >
                  {/* Nama + harga */}
                  <Box
                    sx={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'flex-start',
                      gap: 1,
                    }}
                  >
                    <Typography variant="h6" fontWeight={600}>
                      {item.name}
                    </Typography>
                    <Typography variant="h6" fontWeight={600} color="primary">
                      {item.price.toLocaleString('id-ID', {
                        style: 'currency',
                        currency: 'IDR',
                        maximumFractionDigits: 0,
                      })}
                    </Typography>
                  </Box>

                  {/* Deskripsi */}
                  <Typography variant="body2" color="textSecondary">
                    {descPreview || '-'}
                  </Typography>

                  {/* Tombol View Detail PDF */}
                  {item.detail_file_url && (
                    <Button
                      size="small"
                      variant="outlined"
                      sx={{ mt: 1 }}
                      onClick={() => {
                        const url = getDetailUrl(item.detail_file_url);
                        if (url) {
                          window.open(url, '_blank', 'noopener,noreferrer');
                        }
                      }}
                    >
                      View Detail
                    </Button>
                  )}

                  {/* ⬇️ TAMBAHAN: Quantity + Add to Cart */}
                  <Stack direction="row" spacing={1} alignItems="center" sx={{ mt: 2 }}>
                    <TextField
                      type="number"
                      size="small"
                      value={currentQty}
                      onChange={(e) => {
                        const val = parseInt(e.target.value, 10);
                        if (!isNaN(val)) {
                          handleQuantityChange(item.id, val);
                        }
                      }}
                      inputProps={{ min: 1, max: 999 }}
                      sx={{ width: 80 }}
                    />
                    <Button
                      size="small"
                      variant="contained"
                      fullWidth
                      onClick={() => addToCart(item)}
                    >
                      Add to Cart
                    </Button>
                  </Stack>
                </Box>
              </Card>
            );
          })}

          {!isLoading && items.length === 0 && (
            <Box sx={{ textAlign: 'center', py: 8, width: '100%' }}>
              <Typography variant="h6" color="textSecondary" gutterBottom>
                No products available
              </Typography>
              <Typography variant="body2" color="textSecondary">
                Try adjusting your filters
              </Typography>
            </Box>
          )}
        </Box>

        {/* Filter drawer */}
        <ItemFilterDrawer
          open={filterDrawer.value}
          minPrice={minPrice}
          maxPrice={maxPrice}
          hasImage={hasImage}
          onClose={filterDrawer.setFalse}
          onMinPriceChange={handleMinPriceFilter}
          onMaxPriceChange={handleMaxPriceFilter}
          onHasImageChange={handleHasImageFilter}
          onApply={filterDrawer.setFalse}
        />

        {/* ⬇️ TAMBAHAN: Floating Checkout Button */}
        {cart.length > 0 && (
          <Box
            sx={{
              position: 'fixed',
              bottom: 24,
              right: 24,
              zIndex: 1000,
            }}
          >
            <Button
              variant="contained"
              color="primary"
              size="large"
              startIcon={<IconShoppingCart size={20} />}
              onClick={handleCheckout}
              sx={{
                borderRadius: 2,
                px: 3,
                py: 1.5,
                boxShadow: 3,
              }}
            >
              Checkout ({getTotalItems()} items)
            </Button>
          </Box>
        )}
      </Box>
    );
  }

  // =====================================================================
  // 🟥 MODE MANAGEMENT (admin / punya create / edit / delete) – table CRUD
  // =====================================================================
  return (
    <Box sx={{ p: 3 }}>
      {/* Header */}
      <Box
        sx={{
          mb: 3,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <Box>
          <Typography
            variant="h4"
            component="h1"
            fontWeight={600}
            gutterBottom
          >
            Items Management
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Manage items, prices, images and detail files
          </Typography>
        </Box>
        {canCreate && (
          <Button
            variant="contained"
            color="primary"
            startIcon={<IconPlus size={20} />}
            onClick={handleCreateClick}
            disabled={isLoading}
          >
            Add
          </Button>
        )}
      </Box>

      {/* Error Message */}
      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message ||
              'An error occurred while loading items'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        {/* Filters */}
        <ItemFilters
          search={search}
          minPrice={minPrice}
          maxPrice={maxPrice}
          hasImage={hasImage}
          onSearchChange={handleSearch}
          onFilterClick={filterDrawer.setTrue}
          onReset={handleReset}
        />

        {/* Items Table */}
        <ItemTable
          items={items}
          isLoading={isLoading}
          isDeleting={isDeleting}
          meta={meta}
          onEdit={handleEditClick}
          onDelete={(id) => {
            const item = items.find((it) => it.id === id);
            if (item) {
              void handleDelete(item);
            }
          }}
          onPageChange={handlePageChange}
          onLimitChange={handleLimitChange}
          canEdit={canEdit}
          canDelete={canDelete}
          onUploadImage={handleOpenUpload}
          onUploadDetail={handleOpenUploadDetail}
        />
      </Stack>

      {/* Filter Drawer */}
      <ItemFilterDrawer
        open={filterDrawer.value}
        minPrice={minPrice}
        maxPrice={maxPrice}
        hasImage={hasImage}
        onClose={filterDrawer.setFalse}
        onMinPriceChange={handleMinPriceFilter}
        onMaxPriceChange={handleMaxPriceFilter}
        onHasImageChange={handleHasImageFilter}
        onApply={filterDrawer.setFalse}
      />

      {/* Item Dialog (Create/Edit) */}
      <ItemForm
        open={itemDialog.value}
        mode={dialogState.mode}
        item={dialogState.item}
        onClose={handleDialogClose}
        onSuccess={handleSuccess}
      />

      {/* Upload Image Modal */}
      <ItemsImageUploadModal
        open={uploadDialog.value}
        item={selectedItem}
        loading={uploadMutation.isPending}
        onClose={() => {
          uploadDialog.setFalse();
          setSelectedItem(null);
        }}
        onUpload={handleUpload}
      />

      {/* Upload Detail PDF Modal */}
      <ItemsDetailUploadModal
        open={uploadDetailDialog.value}
        item={detailItem}
        loading={uploadDetailMutation.isPending}
        onClose={() => {
          uploadDetailDialog.setFalse();
          setDetailItem(null);
        }}
        onUpload={handleUploadDetail}
      />
    </Box>
  );
};

export default ItemsPage;