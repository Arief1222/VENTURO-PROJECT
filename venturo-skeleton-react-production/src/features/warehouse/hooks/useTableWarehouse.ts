// src/features/warehouses/hooks/useTableWarehouses.ts
import { useState, useMemo, useCallback } from 'react';
import {
  useGetListWarehouses,
  useDeleteWarehouses,
} from '@/app/api/warehouse/useWarehouseApi';
import type { Warehouse, ListWarehousesParams } from '@/app/api/warehouse/type';
import { useToast } from '@/shared/hooks/useToast';

interface UseTableWarehousesOptions {
  initialPage?: number;
  initialLimit?: number;
  initialParams?: Omit<ListWarehousesParams, 'page' | 'limit'>;
}

export const useTableWarehouses = ({
  initialPage = 1,
  initialLimit = 10,
  initialParams = {},
}: UseTableWarehousesOptions = {}) => {
  const toast = useToast();

  const [page, setPage] = useState(initialPage);
  const [limit, setLimit] = useState(initialLimit);
  const [search, setSearch] = useState(initialParams.search ?? '');

  const params: ListWarehousesParams = useMemo(
    () => ({
      ...initialParams,
      page,
      limit,
      search: search || undefined,
    }),
    [page, limit, search, initialParams],
  );

  const {
    data,
    isLoading,
    isError,
    error,
    refetch,
  } = useGetListWarehouses(params);

  const deleteMutation = useDeleteWarehouses();

  const warehouses: Warehouse[] = data?.data ?? [];

  const meta = undefined as
    | {
        total: number;
        page: number;
        limit: number;
        total_pages: number;
      }
    | undefined;

  const handleDelete = useCallback(
    async (warehouse: Warehouse) => {
      if (!window.confirm(`Yakin ingin menghapus gudang "${warehouse.name}"?`)) {
        return;
      }

      try {
        await deleteMutation.mutateAsync(warehouse.id);
        toast.success('Warehouse deleted successfully!');
        refetch();
      } catch (err: any) {
        const errorMessage = err?.response?.data?.message || 'Failed to delete warehouse';
        toast.error(errorMessage);
        console.error('Delete warehouse error:', err);
      }
    },
    [deleteMutation, toast, refetch],
  );

  const handlePageChange = (newPage: number) => {
    setPage(newPage);
  };

  const handleLimitChange = (newLimit: number) => {
    setLimit(newLimit);
    setPage(1);
  };

  const handleSearchChange = (value: string) => {
    setSearch(value);
    setPage(1);
  };

  const handleReset = () => {
    setSearch('');
    setPage(1);
  };

  return {
    warehouses,
    meta,

    isLoading,
    isError,
    error,
    isDeleting: deleteMutation.isPending,
    page,
    limit,

    search,

    handlePageChange,
    handleLimitChange,
    handleSearch: handleSearchChange,
    handleDelete,
    handleReset,

    refetch,
  };
};
