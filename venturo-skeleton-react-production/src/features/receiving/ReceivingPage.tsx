import React, { useState } from 'react';
import { Box, Button, Typography, Card, Stack, TextField } from '@/shared/components/venturo-ui';
import { IconPlus } from '@tabler/icons-react';

import { ReceivingsTable } from './components/ReceivingTable';
import { ReceivingsForm } from './components/ReceivingForm';
import { useTableReceiving } from './hooks/useTableReceiving';

import { useBoolean, usePermission } from '@/shared/hooks';
import { PERMISSIONS } from '@/app/constants/permission';
import type { Receiving } from '@/app/api/receiving';




const ReceivingPage: React.FC = () => {
  const {
    receivings,
    isLoading,
    isError,
    error,
    isDeleting,
    isPosting,

    search,
    handleSearch,
    handleDelete,
    handlePost,
  } = useTableReceiving();

  const { hasPermission } = usePermission();
  const canView = hasPermission((PERMISSIONS as any).RECEIVINGS_VIEW || (PERMISSIONS as any).INVENTORY_ViEW);
  const canCreate = hasPermission((PERMISSIONS as any).RECEIVINGS_CREATE || (PERMISSIONS as any).INVENTORY_CREATE);
  const canEdit = hasPermission((PERMISSIONS as any).RECEIVINGS_UPDATE || (PERMISSIONS as any).INVENTORY_UPDATE);
  const canDelete = hasPermission((PERMISSIONS as any).RECEIVINGS_DELETE || (PERMISSIONS as any).INVENTORY_DELETE);
  const canPost = hasPermission((PERMISSIONS as any).RECEIVINGS_POST || (PERMISSIONS as any).INVENTORY_POST);

  const dialog = useBoolean();

  const [dialogState, setDialogState] = useState<{
    mode: 'create' | 'edit';
    receiving: Receiving | null;
  }>({ mode: 'create', receiving: null });

  if (!canView) {
    return (
      <Box sx={{ p: 3 }}>
        <Card sx={{ p: 2 }}>
          <Typography>You don&apos;t have permission to view this page.</Typography>
        </Card>
      </Box>
    );
  }

  const handleCreateClick = () => {
    setDialogState({ mode: 'create', receiving: null });
    dialog.setTrue();
  };

  const handleEditClick = (r: Receiving) => {
    setDialogState({ mode: 'edit', receiving: r });
    dialog.setTrue();
  };

  const handleDialogClose = () => {
    dialog.setFalse();
    setTimeout(() => setDialogState({ mode: 'create', receiving: null }), 300);
  };

  return (
    <Box sx={{ p: 3 }}>
      <Box sx={{ mb: 3, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Box>
          <Typography variant="h4" component="h1" fontWeight={600} gutterBottom>
            Penerimaan
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Create receiving (Inventory Transaction IN)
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
            Add Receiving
          </Button>
        )}
      </Box>

      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message || 'An error occurred while loading receivings'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        <Box sx={{ maxWidth: 320 }}>
          <TextField
            label="Search receiving"
            placeholder="Search by code..."
            fullWidth
            value={search}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => handleSearch(e.target.value)}
          />
        </Box>

        <ReceivingsTable
          receivings={receivings}
          isLoading={isLoading}
          isDeleting={isDeleting}
          isPosting={isPosting}
          onEdit={canEdit ? handleEditClick : () => {}}
          onDelete={canDelete ? handleDelete : () => {}}
          onPost={canPost ? handlePost : () => {}}
        />
      </Stack>

      <ReceivingsForm
        open={dialog.value}
        mode={dialogState.mode}
        receiving={dialogState.receiving}
        onClose={handleDialogClose}
        onSuccess={handleDialogClose}
      />
    </Box>
  );
};

export default ReceivingPage;
