// src/features/items/hooks/useTableItems.ts
import { useState, useMemo, useCallback } from 'react';
import {
  useGetListItems,
  useDeleteItems,
} from '@/app/api/items/useItemsApi';
import type { Item, ListItemsParams } from '@/app/api/items/type';
import { useToast } from '@/shared/hooks/useToast';

interface UseTableItemsOptions {
  initialPage?: number;
  initialLimit?: number;
  initialParams?: Omit<ListItemsParams, 'page' | 'limit'>;
}

export const useTableItems = ({
  initialPage = 1,
  initialLimit = 10,
  initialParams = {},
}: UseTableItemsOptions = {}) => {
  const toast = useToast();

  // pagination
  const [page, setPage] = useState(initialPage);
  const [limit, setLimit] = useState(initialLimit);

  // filters
  const [search, setSearch] = useState(initialParams.search ?? '');
  const [minPrice, setMinPrice] = useState<number | undefined>(
    (initialParams as any).min_price
  );
  const [maxPrice, setMaxPrice] = useState<number | undefined>(
    (initialParams as any).max_price
  );
  const [hasImage, setHasImage] = useState<boolean | undefined>(
    (initialParams as any).has_image
  );

  // params untuk API
  const params: ListItemsParams = useMemo(
    () => ({
      ...initialParams,
      page,
      limit,
      search: search || undefined,
      min_price: minPrice,
      max_price: maxPrice,
      has_image: typeof hasImage === 'boolean' ? hasImage : undefined,
    }),
    [page, limit, search, minPrice, maxPrice, hasImage, initialParams]
  );

  // === React Query ===
  const {
    data,
    isLoading,
    isError,
    error,
    refetch,
  } = useGetListItems(params);

  const deleteMutation = useDeleteItems();

  // response endpoint kamu: Item[]
  const items: Item[] = data?.data ?? [];

  // kalau nanti backend kamu pakai meta, tinggal isi di sini
  const meta = undefined as
    | {
        total: number;
        page: number;
        limit: number;
        total_pages: number;
      }
    | undefined;

  // === handlers ===
  const handleDelete = useCallback(
    async (item: Item) => {
      if (!window.confirm(`Yakin ingin menghapus item "${item.name}"?`)) {
        return;
      }

      try {
        await deleteMutation.mutateAsync(item.id);
        toast.success('Item deleted successfully!');
        refetch();
      } catch (err: any) {
        const errorMessage =
          err?.response?.data?.message || 'Failed to delete item';
        toast.error(errorMessage);
        console.error('Delete item error:', err);
      }
    },
    [deleteMutation, toast, refetch]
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

  const handleMinPriceFilter = (value: number | undefined) => {
    setMinPrice(value);
    setPage(1);
  };

  const handleMaxPriceFilter = (value: number | undefined) => {
    setMaxPrice(value);
    setPage(1);
  };

  const handleHasImageFilter = (value: boolean | undefined) => {
    setHasImage(value);
    setPage(1);
  };

  const handleReset = () => {
    setSearch('');
    setMinPrice(undefined);
    setMaxPrice(undefined);
    setHasImage(undefined);
    setPage(1);
  };

  return {
    // data
    items,
    meta,

    // state
    isLoading,
    isError,
    error,
    isDeleting: deleteMutation.isPending,
    page,
    limit,

    // filters
    search,
    minPrice,
    maxPrice,
    hasImage,

    // handlers
    handlePageChange,
    handleLimitChange,
    handleSearch: handleSearchChange,
    handleMinPriceFilter,
    handleMaxPriceFilter,
    handleHasImageFilter,
    handleDelete,
    handleReset,

    // utils
    refetch,
  };
};
