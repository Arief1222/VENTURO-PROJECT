import React from 'react';
import { VenturoTable, Typography } from '@/shared/components/venturo-ui';
import type { VenturoTableColumn, VenturoTableAction } from '@/shared/components/venturo-ui';
import { IconEdit, IconSend } from '@tabler/icons-react';

type Props = {
  rows: any[];
  loading: boolean;
  isSubmitting?: boolean;
  onEdit: (row: any) => void;
  onSubmit: (row: any) => void;
};

export const StockAdjustmentTable: React.FC<Props> = ({
  rows,
  loading,
  isSubmitting = false,
  onEdit,
  onSubmit,
}) => {
  const columns: VenturoTableColumn<any>[] = [
    { id: 'code', header: 'Code', render: (row) => <Typography variant="body2">{row.code}</Typography> },
    { id: 'status', header: 'Status', render: (row) => <Typography variant="body2">{row.status}</Typography> },
    { id: 'warehouse_id', header: 'Warehouse', render: (row) => <Typography variant="body2">{row.warehouse_id}</Typography> },
    { id: 'created_at', header: 'Created', render: (row) => (
      <Typography variant="body2" color="textSecondary">
        {String(row.created_at || '').slice(0, 19).replace('T', ' ')}
      </Typography>
    )},
  ];

  const actions = (row: any): VenturoTableAction<any>[] => [
    {
      icon: <IconEdit size={18} />,
      color: 'primary',
      disabled: isSubmitting || row?.status !== 'DRAFT',
      onClick: () => onEdit(row),
    },
    {
      icon: <IconSend size={18} />,
      color: 'success',
      disabled: isSubmitting || row?.status !== 'DRAFT',
      needsConfirmation: true,
      confirmationTitle: 'Submit Document',
      confirmationMessage: () => `Submit "${row.code}" ke atasan?`,
      onClick: () => onSubmit(row),
    },
  ];

  return (
    <VenturoTable
      columns={columns}
      data={rows}
      loading={loading}
      actions={actions}
      emptyState={{
        title: 'No documents found',
        description: 'Buat draft stock adjustment dulu.',
      }}
      getRowKey={(row) => String(row.id)}
    />
  );
};
