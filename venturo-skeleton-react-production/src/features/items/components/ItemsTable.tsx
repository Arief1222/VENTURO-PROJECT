// src/features/items/components/ItemTable.tsx
import React from 'react';
import {
  VenturoTable,
  Typography,
} from '@/shared/components/venturo-ui';
import type {
  VenturoTableColumn,
  VenturoTableAction,
} from '@/shared/components/venturo-ui';
import { IconEdit, IconTrash, IconPhoto, IconFileText } from '@tabler/icons-react';
import type { Item } from '@/app/api/items/type';
import { IconShoppingCart } from '@tabler/icons-react';

interface ItemTableProps {
  items: Item[];
  isLoading: boolean;
  isDeleting: boolean;
  meta?: {
    total: number;
    page: number;
    limit: number;
    total_pages: number;
  };
  onEdit: (item: Item) => void;
  onDelete: (id: string) => void;
  onPageChange: (page: number) => void;
  onLimitChange: (limit: number) => void;
  canEdit?: boolean;
  canDelete?: boolean;
  /** ➕ callback baru untuk upload image */
  onUploadImage?: (item: Item) => void;
  onUploadDetail?: (item: Item) => void; 
  onAddToCart?: (item: Item, qty: number) => void;
  
}

export const ItemTable: React.FC<ItemTableProps> = ({
  items,
  isLoading,
  isDeleting,
  meta,
  onEdit,
  onDelete,
  onPageChange,
  onLimitChange,
  canEdit = true,
  canDelete = true,
  onAddToCart,
  onUploadImage,
  onUploadDetail,
}) => {
  const columns: VenturoTableColumn<Item>[] = [
    {
      id: 'name',
      header: 'Name',
      render: (item) => (
        <Typography variant="body2" fontWeight={500}>
          {item.name}
        </Typography>
      ),
    },
{
  id: 'description',
  header: 'Description',
  render: (item) => {
    const html = item.description || '';
    const plain = html.replace(/<[^>]+>/g, ''); // strip tag
    const preview =
      plain.length > 80 ? plain.slice(0, 80).trim() + '…' : plain || '-';

    return (
      <Typography variant="body2" color="textSecondary">
        {preview}
      </Typography>
    );
  },
},


    {
      id: 'price',
      header: 'Price',
      render: (item) => (
        <Typography variant="body2">
          {typeof item.price === 'number'
            ? item.price.toLocaleString('id-ID', {
                style: 'currency',
                currency: 'IDR',
                maximumFractionDigits: 0,
              })
            : item.price ?? '-'}
        </Typography>
      ),
    },
  ];

const getActions = (item: Item): VenturoTableAction<Item>[] => {
  const actions: VenturoTableAction<Item>[] = [];

    if (canEdit) {
      actions.push({
        icon: <IconEdit size={18} />,
        onClick: () => onEdit(item),
        color: 'primary',
        disabled: isDeleting,
      });
    }

    if (onAddToCart) {
      actions.push({
        icon: <IconShoppingCart size={18} />,
        color: 'success',
        tooltip: 'Add to cart',
        onClick: () => onAddToCart(item, 1),
      });
    }

    // ➕ tombol Upload Image
    if (onUploadImage) {
      actions.push({
        icon: <IconPhoto size={18} />,
        onClick: () => onUploadImage(item),
        color: 'secondary',
        disabled: isDeleting,
        tooltip: 'Upload image',
      });
    }

    // ➕ tombol Upload Detail PDF

  if (onUploadDetail) {
    actions.push({
      icon: <IconFileText size={18} />,
      onClick: () => onUploadDetail(item),
      color: 'secondary',
      disabled: isDeleting,
      tooltip: 'Upload product detail (PDF)',
    });
  }


    if (canDelete) {
      actions.push({
        icon: <IconTrash size={18} />,
        onClick: () => onDelete(item.id),
        color: 'error',
        disabled: isDeleting,
        needsConfirmation: true,
        confirmationTitle: 'Confirm Delete',
        confirmationMessage: () =>
          `Are you sure you want to delete item ${item.name}? This action cannot be undone.`,
      });
    }

    return actions;
  };

  return (
    <VenturoTable
      columns={columns}
      data={items}
      loading={isLoading}
      pagination={meta}
      onPageChange={onPageChange}
      onLimitChange={onLimitChange}
      actions={getActions}
      emptyState={{
        title: 'No items found',
        description:
          'Try adding a new item or adjust your search/filter criteria.',
      }}
      getRowKey={(item) => item.id}
    />
  );
};
