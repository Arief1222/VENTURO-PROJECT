// src/features/warehouse/components/WarehouseTable.tsx
import React from 'react';
import {
  VenturoTable,
  Typography,
} from '@/shared/components/venturo-ui';
import type {
  VenturoTableColumn,
  VenturoTableAction,
} from '@/shared/components/venturo-ui';
import { IconEdit, IconTrash, IconMapPin } from '@tabler/icons-react';
import type { Warehouse } from '@/app/api/warehouse/type';

interface WarehousesTableProps {
  warehouses: Warehouse[];
  isLoading: boolean;
  isDeleting: boolean;
  onEdit: (warehouse: Warehouse) => void;
  onDelete: (warehouse: Warehouse) => void;
}

export const WarehousesTable: React.FC<WarehousesTableProps> = ({
  warehouses,
  isLoading,
  isDeleting,
  onEdit,
  onDelete,
}) => {
  const columns: VenturoTableColumn<Warehouse>[] = [
    {
      id: 'name',
      header: 'Warehouse Name',
      render: (row) => (
        <Typography variant="body2" fontWeight={500}>
          {row.name}
        </Typography>
      ),
    },
    {
      id: 'chief_id',
      header: 'Chief',
      render: (row) => (
        <Typography variant="body2">
          {/* kalau backend sudah kirim chief_name, pakai itu;
             fallback ke chief_id atau '-' */}
          {row.chief_name || row.chief_id || '-'}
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
    {
      id: 'google_maps_link',
      header: 'Google Maps',
      render: (row) =>
        row.google_maps_link ? (
          <a
            href={row.google_maps_link}
            target="_blank"
            rel="noopener noreferrer"
            style={{ textDecoration: 'none', display: 'inline-flex', alignItems: 'center', gap: 4 }}
          >
            <IconMapPin size={16} />
            <Typography variant="body2" color="primary">
              Open Map
            </Typography>
          </a>
        ) : (
          <Typography variant="body2" color="textSecondary">
            -
          </Typography>
        ),
    },
  ];

  const getActions = (
    row: Warehouse,
  ): VenturoTableAction<Warehouse>[] => [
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
        `Are you sure you want to delete warehouse ${row.name}? This action cannot be undone.`,
    },
  ];

  return (
    <VenturoTable
      columns={columns}
      data={warehouses}
      loading={isLoading}
      actions={getActions}
      emptyState={{
        title: 'No warehouses found',
        description: 'Try adding a new warehouse.',
      }}
      getRowKey={(row) => row.id}
    />
  );
};
