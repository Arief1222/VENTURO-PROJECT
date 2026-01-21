import { useEffect, useState } from 'react';
import { stockadjustmentApi } from '@/app/api/stock_adjustment';

type Option = { id: string; name: string };

export const useStockAdjustmentOptions = () => {
  const [warehouses, setWarehouses] = useState<Option[]>([]);
  const [items, setItems] = useState<Option[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let mounted = true;

    (async () => {
      try {
        setLoading(true);
        const [wRes, iRes] = await Promise.all([
          stockadjustmentApi.optionsWarehouses(),
          stockadjustmentApi.optionsItems(''),
        ]);

        if (!mounted) return;
        setWarehouses(wRes.data?.data ?? []);
        setItems(iRes.data?.data ?? []);
      } catch (e) {
        // kalau mau: console.log(e)
        if (mounted) {
          setWarehouses([]);
          setItems([]);
        }
      } finally {
        if (mounted) setLoading(false);
      }
    })();

    return () => {
      mounted = false;
    };
  }, []);

  return { warehouses, items, loading };
};
