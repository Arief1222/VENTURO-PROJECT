import { useMemo, useState } from 'react';
import { useGetListReceivings, useDeleteReceiving, usePostReceivingPost } from '@/app/api/receiving';
import type { Receiving } from '@/app/api/receiving';

export const useTableReceiving = () => {
  const [search, setSearch] = useState('');

  const listQuery = useGetListReceivings({ search });

  const deleteMut = useDeleteReceiving();
  const postMut = usePostReceivingPost();

  const receivings = useMemo<Receiving[]>(
    () => listQuery.data?.data ?? [],
    [listQuery.data]
  );

  const handleSearch = (val: string) => setSearch(val);

  const handleDelete = async (row: Receiving) => {
    await deleteMut.mutateAsync(row.id);
  };

  const handlePost = async (row: Receiving) => {
    await postMut.mutateAsync(row.id);
  };

  return {
    receivings,
    isLoading: listQuery.isLoading,
    isError: listQuery.isError,
    error: listQuery.error,

    search,
    handleSearch,

    isDeleting: deleteMut.isPending,
    isPosting: postMut.isPending,

    handleDelete,
    handlePost,

    refetch: listQuery.refetch,
  };
};
