import { useCallback, useMemo, useState } from 'react';
import { useToast } from '@/shared/hooks/useToast';
import { stockadjustmentApi } from '@/app/api/stock_adjustment';

export const useTableStockAdjustment = () => {
  const toast = useToast();

  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState<any[]>([]);
  const [error, setError] = useState<any>(null);

  const [isSubmitting, setIsSubmitting] = useState(false);

  const fetchList = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await stockadjustmentApi.listMine();
      const payload = (res as any)?.data;
      const list = payload?.data ?? payload ?? [];
      setData(Array.isArray(list) ? list : []);
    } catch (e: any) {
      setError(e);
      toast.error(e?.response?.data?.message || 'Failed load stock adjustments');
    } finally {
      setLoading(false);
    }
  }, [toast]);

  const handleSubmit = useCallback(
    async (row: any) => {
      if (!row?.id) return;

      // biar gak double confirm (karena table bisa pakai needsConfirmation juga)
      if (!window.confirm(`Submit "${row.code}" ke atasan?`)) return;

      setIsSubmitting(true);
      try {
        await stockadjustmentApi.submit(String(row.id));
        toast.success('Submitted');
        await fetchList();
      } catch (e: any) {
        toast.error(e?.response?.data?.message || 'Submit failed');
      } finally {
        setIsSubmitting(false);
      }
    },
    [fetchList, toast],
  );

  const filtered = useMemo(() => {
    if (!search) return data;
    const s = search.toLowerCase();
    return data.filter((d) =>
      String(d?.code || '').toLowerCase().includes(s),
    );
  }, [data, search]);

  return {
    rows: filtered,
    isLoading: loading,
    isSubmitting,
    isError: !!error,
    error,
    search,
    handleSearch: (v: string) => setSearch(v),
    handleReset: () => setSearch(''),
    refetch: fetchList,
    handleSubmit,
  };
};
