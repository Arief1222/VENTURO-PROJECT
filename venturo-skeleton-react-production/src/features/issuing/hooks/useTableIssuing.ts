import { useMemo, useState } from 'react';
import { useToast } from '@/shared/hooks/useToast';
import type { Issuing } from '@/app/api/issuing/type';
import { useGetListIssuings, useDeleteIssuing, usePostIssuingPost } from '@/app/api/issuing/useIssuingApi';

export const useTableIssuing = () => {
  const toast = useToast();
  const [search, setSearch] = useState('');

  const listQ = useGetListIssuings({ search });

  const delMut = useDeleteIssuing();
  const postMut = usePostIssuingPost();

  const issuings: Issuing[] = useMemo(() => listQ.data?.data ?? [], [listQ.data]);

  const handleSearch = (v: string) => setSearch(v);

  const handleDelete = async (row: Issuing) => {
    try {
      await delMut.mutateAsync(row.id);
      toast.success('Issuing deleted');
    } catch (e: any) {
      toast.error(e?.response?.data?.error || 'Failed to delete issuing');
    }
  };

  const handlePost = async (row: Issuing) => {
    try {
      await postMut.mutateAsync(row.id);
      toast.success('Issuing posted');
    } catch (e: any) {
      toast.error(e?.response?.data?.error || 'Failed to post issuing');
    }
  };

  return {
    issuings,
    isLoading: listQ.isLoading,
    isError: listQ.isError,
    error: listQ.error,

    isDeleting: delMut.isPending,
    isPosting: postMut.isPending,

    search,
    handleSearch,
    handleDelete,
    handlePost,
  };
};
