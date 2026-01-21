// src/features/items/components/ItemsDetailUploadModal.tsx
import React, { useState, useEffect, ChangeEvent } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  Box,
  Typography,
} from '@/shared/components/venturo-ui';
import type { Item } from '@/app/api/items/type';

interface ItemsDetailUploadModalProps {
  open: boolean;
  item: Item | null;
  loading: boolean;
  onClose: () => void;
  onUpload: (file: File) => void;
}

export const ItemsDetailUploadModal: React.FC<ItemsDetailUploadModalProps> = ({
  open,
  item,
  loading,
  onClose,
  onUpload,
}) => {
  const [file, setFile] = useState<File | null>(null);

  useEffect(() => {
    if (!open) {
      setFile(null);
    }
  }, [open]);

  const handleFileChange = (e: ChangeEvent<HTMLInputElement>) => {
    const selected = e.target.files?.[0] || null;
    setFile(selected);
  };

  const handleSubmit = () => {
    if (!file) return;
    onUpload(file);
  };

  return (
    <Dialog open={open} onClose={loading ? undefined : onClose} maxWidth="xs" fullWidth>
      <DialogTitle>
        Upload Product Detail (PDF){item ? ` for "${item.name}"` : ''}
      </DialogTitle>

      <DialogContent dividers>
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
          <Typography variant="body2" color="textSecondary">
            Choose a PDF file that contains detailed product information.
          </Typography>

          <Button variant="outlined" component="label" disabled={loading}>
            {file ? 'Change file' : 'Choose PDF file'}
            <input
              type="file"
              accept="application/pdf"
              hidden
              onChange={handleFileChange}
            />
          </Button>

          {file && (
            <Typography variant="caption">
              Selected: <strong>{file.name}</strong>
            </Typography>
          )}
        </Box>
      </DialogContent>

      <DialogActions>
        <Button onClick={onClose} color="inherit" disabled={loading}>
          Cancel
        </Button>
        <Button
          onClick={handleSubmit}
          color="primary"
          variant="contained"
          disabled={!file || loading}
        >
          {loading ? 'Uploading...' : 'Upload'}
        </Button>
      </DialogActions>
    </Dialog>
  );
};
