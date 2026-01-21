import { useCallback, useMemo, useState } from 'react';
import { useToast } from '@/shared/hooks/useToast';
import { stockadjustmentApi } from '@/app/api/stock_adjustment';

export const useTableStockAdjustmentApproval = () => {
  const toast = useToast();

  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState<any[]>([]);
  const [error, setError] = useState<any>(null);
  const [isActing, setIsActing] = useState(false);

  const fetchList = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await stockadjustmentApi.listSubmitted();
      const payload = (res as any)?.data;
      const list = payload?.data ?? payload ?? [];
      setData(Array.isArray(list) ? list : []);
    } catch (e: any) {
      setError(e);
      toast.error(e?.response?.data?.message || 'Failed load submitted list');
    } finally {
      setLoading(false);
    }
  }, [toast]);

  const approve = useCallback(
    async (row: any) => {
      if (!row?.id) return;
      if (!window.confirm(`Approve "${row.code}"? (stok akan diposting)`)) return;

      setIsActing(true);
      try {
        await stockadjustmentApi.approve(String(row.id));
        toast.success('Approved');
        await fetchList();
      } catch (e: any) {
        toast.error(e?.response?.data?.message || 'Approve failed');
      } finally {
        setIsActing(false);
      }
    },
    [fetchList, toast],
  );

  const reject = useCallback(
    async (row: any) => {
      if (!row?.id) return;

      const reason = window.prompt('Reject reason:', '');
      if (!reason) return;

      setIsActing(true);
      try {
        await stockadjustmentApi.reject(String(row.id), { reason });
        toast.success('Rejected');
        await fetchList();
      } catch (e: any) {
        toast.error(e?.response?.data?.message || 'Reject failed');
      } finally {
        setIsActing(false);
      }
    },
    [fetchList, toast],
  );

  const filtered = useMemo(() => {
    if (!search) return data;
    const s = search.toLowerCase();
    return data.filter((d) => String(d?.code || '').toLowerCase().includes(s));
  }, [data, search]);

  return {
    rows: filtered,
    isLoading: loading,
    isActing,
    isError: !!error,
    error,
    search,
    handleSearch: (v: string) => setSearch(v),
    refetch: fetchList,
    approve,
    reject,
  };
};
