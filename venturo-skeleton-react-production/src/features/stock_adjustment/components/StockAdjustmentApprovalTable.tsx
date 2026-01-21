import React from 'react';
import { VenturoTable, Typography } from '@/shared/components/venturo-ui';
import type { VenturoTableColumn, VenturoTableAction } from '@/shared/components/venturo-ui';
import { IconCheck, IconX } from '@tabler/icons-react';

type Props = {
  rows: any[];
  loading: boolean;
  isActing: boolean;
  onApprove: (row: any) => void;
  onReject: (row: any) => void;
};

export const StockAdjustmentApprovalTable: React.FC<Props> = ({
  rows,
  loading,
  isActing,
  onApprove,
  onReject,
}) => {
  const columns: VenturoTableColumn<any>[] = [
    { id: 'code', header: 'Code', render: (row) => <Typography variant="body2">{row.code}</Typography> },
    { id: 'created_by', header: 'Created By', render: (row) => <Typography variant="body2">{row.created_by}</Typography> },
    { id: 'warehouse_id', header: 'Warehouse', render: (row) => <Typography variant="body2">{row.warehouse_id}</Typography> },
    { id: 'submitted_at', header: 'Submitted', render: (row) => (
      <Typography variant="body2" color="textSecondary">
        {String(row.submitted_at || '').slice(0, 19).replace('T', ' ')}
      </Typography>
    )},
  ];

  const actions = (row: any): VenturoTableAction<any>[] => [
    {
      icon: <IconCheck size={18} />,
      color: 'success',
      disabled: isActing,
      needsConfirmation: true,
      confirmationTitle: 'Approve',
      confirmationMessage: () => `Approve "${row.code}"?`,
      onClick: () => onApprove(row),
    },
    {
      icon: <IconX size={18} />,
      color: 'error',
      disabled: isActing,
      onClick: () => onReject(row),
    },
  ];

  return (
    <VenturoTable
      columns={columns}
      data={rows}
      loading={loading}
      actions={actions}
      emptyState={{
        title: 'No submissions',
        description: 'Tidak ada dokumen menunggu approval.',
      }}
      getRowKey={(row) => String(row.id)}
    />
  );
};
