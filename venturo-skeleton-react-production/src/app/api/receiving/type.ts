export type ReceivingStatus = 'DRAFT' | 'POSTED' | 'CANCELLED';
export type ReceivingType = 'IN';

export interface ReceivingItem {
  id: string;
  transaction_id: string;
  item_id: string;
  qty: number;
  unit_cost: number;   // ✅ baru
  total_cost: number;  // ✅ baru
  note?: string | null;
}

export interface Receiving {
  id: string;
  code: string;
  type: ReceivingType; // IN
  date: string; // YYYY-MM-DD (atau ISO dari backend)
  warehouse_to_id?: string | null;
  supplier_id?: string | null;
  description?: string | null;
  status: ReceivingStatus;

  created_by: string;
  approved_by?: string | null;

  created_at: string;
  updated_at: string;

  items?: ReceivingItem[];
}

export interface CreateReceivingItemData {
  item_id: string;
  qty: number;
  unit_cost: number; 
  note?: string | null;
}

export interface CreateReceivingData {
  date: string;               // YYYY-MM-DD
  warehouse_id: string;       // warehouse_to_id
  supplier_id?: string | null;
  description?: string | null;
  items: CreateReceivingItemData[];
}

export interface UpdateReceivingData extends CreateReceivingData {}

export interface ListReceivingsParams {
  search?: string;
  status?: ReceivingStatus;
  warehouse_id?: string;
  supplier_id?: string;
}
