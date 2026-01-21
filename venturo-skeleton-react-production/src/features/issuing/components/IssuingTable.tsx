import React, { useMemo } from 'react';
import { VenturoTable, Typography } from '@/shared/components/venturo-ui';
import type { VenturoTableColumn, VenturoTableAction } from '@/shared/components/venturo-ui';
import { IconEdit, IconTrash, IconCheck } from '@tabler/icons-react';

import type { Issuing } from '@/app/api/issuing/type';
import { useGetListWarehouses } from '@/app/api/warehouse/useWarehouseApi';

interface IssuingsTableProps {
  issuings: Issuing[];
  isLoading: boolean;
  isDeleting: boolean;
  isPosting: boolean;
  onEdit: (row: Issuing) => void;
  onDelete: (row: Issuing) => void;
  onPost: (row: Issuing) => void;
}

const formatMoney = (n: number) =>
  new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 }).format(n);

export const IssuingTable: React.FC<IssuingsTableProps> = ({
  issuings,
  isLoading,
  isDeleting,
  isPosting,
  onEdit,
  onDelete,
  onPost,
}) => {
  const warehousesQ = useGetListWarehouses({}, { staleTime: 5 * 60 * 1000 } as any);
  const warehouses = (warehousesQ as any)?.data?.data ?? [];

  const whMap = useMemo(() => {
    const m = new Map<string, string>();
    for (const w of warehouses || []) {
      if (w?.id) m.set(w.id, w.name || w.id);
    }
    return m;
  }, [warehouses]);

  const columns: VenturoTableColumn<Issuing>[] = [
    {
      id: 'code',
      header: 'Code',
      render: (row) => (
        <Typography variant="body2" fontWeight={500}>
          {row.code}
        </Typography>
      ),
    },
    {
      id: 'date',
      header: 'Date',
      render: (row) => (
        <Typography variant="body2">{(row.date || '').slice(0, 10)}</Typography>
      ),
    },
    {
      id: 'warehouse_from_id',
      header: 'Warehouse',
      render: (row) => {
        const id = row.warehouse_from_id || '';
        const name = id ? (whMap.get(id) || id) : '-';

        return (
          <Typography
            variant="body2"
            title={id || undefined}
            sx={{
              maxWidth: 260,
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
          >
            {name}
          </Typography>
        );
      },
    },

    // ✅ Total Qty (sum item.qty)
    {
      id: 'total_qty',
      header: 'Total Qty',
      render: (row) => {
        const totalQty =
          (row.items || []).reduce((sum, it) => sum + (Number(it.qty) || 0), 0);

        return <Typography variant="body2">{totalQty || '-'}</Typography>;
      },
    },

    // ✅ COGS (sum item.total_cost) → cuma meaningful setelah POSTED
    {
      id: 'cogs',
      header: 'COGS',
      render: (row) => {
        if (row.status !== 'POSTED') {
          return (
            <Typography variant="body2" color="textSecondary">
              -
            </Typography>
          );
        }

        const totalCost =
          (row.items || []).reduce((sum, it) => sum + (Number(it.total_cost) || 0), 0);

        return (
          <Typography variant="body2" fontWeight={600}>
            {formatMoney(totalCost)}
          </Typography>
        );
      },
    },

    {
      id: 'status',
      header: 'Status',
      render: (row) => (
        <Typography
          variant="body2"
          color={row.status === 'POSTED' ? 'success.main' : 'textSecondary'}
          sx={{ fontWeight: 500 }}
        >
          {row.status}
        </Typography>
      ),
    },
  ];

  const getActions = (row: Issuing): VenturoTableAction<Issuing>[] => {
    const isDraft = row.status === 'DRAFT';
    const disabled = isDeleting || isPosting || !isDraft;

    return [
      {
        icon: <IconEdit size={18} />,
        onClick: () => onEdit(row),
        color: 'primary',
        disabled,
      },
      {
        icon: <IconCheck size={18} />,
        onClick: () => onPost(row),
        color: 'success' as any,
        disabled,
        needsConfirmation: true,
        confirmationTitle: 'Post Issuing',
        confirmationMessage: () =>
          `Post issuing ${row.code}? Stock will be deducted and this cannot be edited anymore.`,
      },
      {
        icon: <IconTrash size={18} />,
        onClick: () => onDelete(row),
        color: 'error',
        disabled,
        needsConfirmation: true,
        confirmationTitle: 'Confirm Delete',
        confirmationMessage: () =>
          `Delete issuing ${row.code}? This action cannot be undone.`,
      },
    ];
  };

  return (
    <VenturoTable
      columns={columns}
      data={issuings}
      loading={isLoading || (warehousesQ as any).isLoading}
      actions={getActions}
      emptyState={{
        title: 'No issuings found',
        description: 'Try adding a new issuing.',
      }}
      getRowKey={(row) => row.id}
    />
  );
};
