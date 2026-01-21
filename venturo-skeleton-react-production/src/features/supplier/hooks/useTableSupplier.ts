import { useCallback, useMemo } from 'react';
import { useGetListSuppliers, useDeleteSuppliers } from '@/app/api/supplier/useSupplierApi';
import type { Supplier, ListSuppliersParams } from '@/app/api/supplier/type';
import { useToast } from '@/shared/hooks/useToast';

interface UseTableSuppliersOptions {
  initialParams?: Omit<ListSuppliersParams, 'page' | 'limit'>;
}

export const useTableSuppliers = ({ initialParams = {} }: UseTableSuppliersOptions = {}) => {
  const toast = useToast();

  // untuk saat ini tanpa pagination dulu
  const params: ListSuppliersParams = useMemo(
    () => ({
      ...initialParams,
    }),
    [initialParams],
  );

  const { data, isLoading, isError, error, refetch } = useGetListSuppliers(params);
  const deleteMutation = useDeleteSuppliers();

  const suppliers: Supplier[] = data?.data ?? [];

  const handleDelete = useCallback(
    async (supplier: Supplier) => {
      if (!window.confirm(`Are you sure you want to delete supplier "${supplier.name}"?`)) {
        return;
      }

      try {
        await deleteMutation.mutateAsync(supplier.id);
        toast.success('Supplier deleted successfully');
        refetch();
      } catch (err: any) {
        const msg = err?.response?.data?.message || 'Failed to delete supplier';
        toast.error(msg);
        console.error('Delete supplier error:', err);
      }
    },
    [deleteMutation, toast, refetch],
  );

  return {
    suppliers,
    isLoading,
    isError,
    error,
    isDeleting: deleteMutation.isPending,
    handleDelete,
    refetch,
  };
};
