import React, { useState } from 'react';
import { Box, Button, Typography, Card, Stack, TextField } from '@/shared/components/venturo-ui';
import { IconPlus } from '@tabler/icons-react';

import { IssuingTable } from './components/IssuingTable';
import { IssuingForm } from './components/IssuingForm';
import { useTableIssuing } from './hooks/useTableIssuing';

import { useBoolean, usePermission } from '@/shared/hooks';
import { PERMISSIONS } from '@/app/constants/permission';
import type { Issuing } from '@/app/api/issuing/type';

const IssuingPage: React.FC = () => {
  const {
    issuings,
    isLoading,
    isError,
    error,
    isDeleting,
    isPosting,

    search,
    handleSearch,
    handleDelete,
    handlePost,
  } = useTableIssuing();

  const { hasPermission } = usePermission();
  const canView = hasPermission((PERMISSIONS as any).ISSUINGS_VIEW || (PERMISSIONS as any).INVENTORY_VIEW);
  const canCreate = hasPermission((PERMISSIONS as any).ISSUINGS_CREATE || (PERMISSIONS as any).INVENTORY_CREATE);
  const canEdit = hasPermission((PERMISSIONS as any).ISSUINGS_UPDATE || (PERMISSIONS as any).INVENTORY_UPDATE);
  const canDelete = hasPermission((PERMISSIONS as any).ISSUINGS_DELETE || (PERMISSIONS as any).INVENTORY_DELETE);
  const canPost = hasPermission((PERMISSIONS as any).ISSUINGS_POST || (PERMISSIONS as any).INVENTORY_POST);

  const dialog = useBoolean();

  const [dialogState, setDialogState] = useState<{
    mode: 'create' | 'edit';
    issuing: Issuing | null;
  }>({ mode: 'create', issuing: null });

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
    setDialogState({ mode: 'create', issuing: null });
    dialog.setTrue();
  };

  const handleEditClick = (r: Issuing) => {
    setDialogState({ mode: 'edit', issuing: r });
    dialog.setTrue();
  };

  const handleDialogClose = () => {
    dialog.setFalse();
    setTimeout(() => setDialogState({ mode: 'create', issuing: null }), 300);
  };

  return (
    <Box sx={{ p: 3 }}>
      <Box sx={{ mb: 3, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Box>
          <Typography variant="h4" component="h1" fontWeight={600} gutterBottom>
            Pengeluaran
          </Typography>
          <Typography variant="body2" color="textSecondary">
            Create issuing (Inventory Transaction OUT)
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
            Add Issuing
          </Button>
        )}
      </Box>

      {isError && (
        <Card sx={{ mb: 2, p: 2, bgcolor: 'error.light' }}>
          <Typography color="error">
            {(error as any)?.message || 'An error occurred while loading issuings'}
          </Typography>
        </Card>
      )}

      <Stack direction="column" gap={2}>
        <Box sx={{ maxWidth: 320 }}>
          <TextField
            label="Search issuing"
            placeholder="Search by code..."
            fullWidth
            value={search}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => handleSearch(e.target.value)}
          />
        </Box>

        <IssuingTable
          issuings={issuings}
          isLoading={isLoading}
          isDeleting={isDeleting}
          isPosting={isPosting}
          onEdit={canEdit ? handleEditClick : () => {}}
          onDelete={canDelete ? handleDelete : () => {}}
          onPost={canPost ? handlePost : () => {}}
        />
      </Stack>

      <IssuingForm
        open={dialog.value}
        mode={dialogState.mode}
        issuing={dialogState.issuing}
        onClose={handleDialogClose}
        onSuccess={handleDialogClose}
      />
    </Box>
  );
};

export default IssuingPage;
