import React from 'react';
import { VenturoTable, Typography } from '@/shared/components/venturo-ui';
import type { VenturoTableColumn, VenturoTableAction } from '@/shared/components/venturo-ui';
import { IconEdit, IconTrash, IconCheck } from '@tabler/icons-react';

import type { Receiving } from '@/app/api/receiving';

interface ReceivingsTableProps {
  receivings: Receiving[];
  isLoading: boolean;
  isDeleting: boolean;
  isPosting: boolean;
  onEdit: (row: Receiving) => void;
  onDelete: (row: Receiving) => void;
  onPost: (row: Receiving) => void;
}

// ✅ formatter harga
const formatMoney = (value: number) =>
  new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
  }).format(value);

export const ReceivingsTable: React.FC<ReceivingsTableProps> = ({
  receivings,
  isLoading,
  isDeleting,
  isPosting,
  onEdit,
  onDelete,
  onPost,
}) => {
  const columns: VenturoTableColumn<Receiving>[] = [
    {
      id: 'code',
      header: 'Code',
      render: (row) => <Typography fontWeight={500}>{row.code}</Typography>,
    },
    {
      id: 'date',
      header: 'Date',
      render: (row) => (
        <Typography>{(row.date || '').slice(0, 10)}</Typography>
      ),
    },

    // ✅ TOTAL QTY
    {
      id: 'total_qty',
      header: 'Qty',
      render: (row: any) => {
        const items = Array.isArray(row.items) ? row.items : [];
        const totalQty = items.reduce(
          (sum: number, it: any) => sum + Number(it.qty || 0),
          0
        );

        return <Typography>{totalQty}</Typography>;
      },
    },

    // ✅ TOTAL HARGA
    {
      id: 'total_cost',
      header: 'Total Cost',
      render: (row: any) => {
        const items = Array.isArray(row.items) ? row.items : [];
        const totalCost = items.reduce((sum: number, it: any) => {
          // prioritas pakai total_cost
          if (it.total_cost && it.total_cost > 0) return sum + it.total_cost;
          return sum + (it.qty || 0) * (it.unit_cost || 0);
        }, 0);

        return <Typography>{formatMoney(totalCost)}</Typography>;
      },
    },

    {
      id: 'status',
      header: 'Status',
      render: (row) => (
        <Typography color="textSecondary">{row.status}</Typography>
      ),
    },
    {
      id: 'warehouse_to_id',
      header: 'Warehouse',
      render: (row) => <Typography>{row.warehouse_to_id || '-'}</Typography>,
    },
    {
      id: 'supplier_id',
      header: 'Supplier',
      render: (row) => (
        <Typography color="textSecondary">
          {row.supplier_id || '-'}
        </Typography>
      ),
    },
  ];

  const getActions = (row: Receiving): VenturoTableAction<Receiving>[] => {
    const isDraft = row.status === 'DRAFT';

    return [
      {
        icon: <IconEdit size={18} />,
        onClick: () => onEdit(row),
        disabled: !isDraft || isDeleting || isPosting,
      },
      {
        icon: <IconCheck size={18} />,
        onClick: () => onPost(row),
        color: 'success' as any,
        disabled: !isDraft || isDeleting || isPosting,
      },
      {
        icon: <IconTrash size={18} />,
        onClick: () => onDelete(row),
        color: 'error',
        disabled: !isDraft || isDeleting || isPosting,
      },
    ];
  };

  return (
    <VenturoTable
      columns={columns}
      data={receivings}
      loading={isLoading}
      actions={getActions}
      getRowKey={(row) => row.id}
      emptyState={{
        title: 'No receivings found',
        description: 'Try adding a new receiving.',
      }}
    />
  );
};
