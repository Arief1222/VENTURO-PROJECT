import React from 'react';
import {
  VenturoTable,
  Typography,
} from '@/shared/components/venturo-ui';
import type {
  VenturoTableColumn,
  VenturoTableAction,
} from '@/shared/components/venturo-ui';
import { IconEdit, IconTrash } from '@tabler/icons-react';
import type { Supplier } from '@/app/api/supplier/type';

interface SuppliersTableProps {
  suppliers: Supplier[];
  isLoading: boolean;
  isDeleting: boolean;
  onEdit: (supplier: Supplier) => void;
  onDelete: (supplier: Supplier) => void;
}

export const SuppliersTable: React.FC<SuppliersTableProps> = ({
  suppliers,
  isLoading,
  isDeleting,
  onEdit,
  onDelete,
}) => {
  const columns: VenturoTableColumn<Supplier>[] = [
    {
      id: 'name',
      header: 'Supplier Name',
      render: (row) => (
        <Typography variant="body2" fontWeight={500}>
          {row.name}
        </Typography>
      ),
    },
    {
      id: 'contact_person',
      header: 'Contact Person',
      render: (row) => (
        <Typography variant="body2">
          {row.contact_person}
        </Typography>
      ),
    },
    {
      id: 'contact_email',
      header: 'Email',
      render: (row) => (
        <Typography variant="body2" color="textSecondary">
          {row.contact_email || '-'}
        </Typography>
      ),
    },
    {
      id: 'contact_phone',
      header: 'Phone',
      render: (row) => (
        <Typography variant="body2">
          {row.contact_phone || '-'}
        </Typography>
      ),
    },
    {
      id: 'address',
      header: 'Address',
      render: (row) => (
        <Typography variant="body2" color="textSecondary">
          {row.address || '-'}
        </Typography>
      ),
    },
  ];

  const getActions = (row: Supplier): VenturoTableAction<Supplier>[] => [
    {
      icon: <IconEdit size={18} />,
      onClick: () => onEdit(row),
      color: 'primary',
      disabled: isDeleting,
    },
    {
      icon: <IconTrash size={18} />,
      onClick: () => onDelete(row),
      color: 'error',
      disabled: isDeleting,
      needsConfirmation: true,
      confirmationTitle: 'Confirm Delete',
      confirmationMessage: () =>
        `Are you sure you want to delete supplier ${row.name}? This action cannot be undone.`,
    },
  ];

  return (
    <VenturoTable
      columns={columns}
      data={suppliers}
      loading={isLoading}
      actions={getActions}
      emptyState={{
        title: 'No suppliers found',
        description: 'Try adding a new supplier.',
      }}
      getRowKey={(row) => row.id}
    />
  );
};
