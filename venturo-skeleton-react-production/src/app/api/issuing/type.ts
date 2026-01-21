export type IssuingStatus = 'DRAFT' | 'POSTED' | 'CANCELLED';
export type IssuingType = 'OUT';

export type IssuingItem = {
  id: string;
  transaction_id: string;
  item_id: string;
  qty: number;
  unit_cost?: number;   // diisi setelah POST (dari HPP)
  total_cost?: number;  // diisi setelah POST
  note?: string | null;
};

export type Issuing = {
  id: string;
  code: string;
  type: IssuingType;
  date: string;
  warehouse_from_id?: string | null;
  description?: string | null;
  status: IssuingStatus;
  created_by: string;
  approved_by?: string | null;
  items?: IssuingItem[];
};

export type CreateIssuingItemData = {
  item_id: string;
  qty: number;
  note: string | null;
  unit_cost?: number;
  total_cost?: number;
};


export type CreateIssuingData = {
  date: string;              // YYYY-MM-DD
  warehouse_id: string;      // warehouse_from_id
  description?: string | null;
  items: CreateIssuingItemData[];
};

export type UpdateIssuingData = CreateIssuingData;

export type ListIssuingsParams = {
  search?: string;
  status?: IssuingStatus;
  warehouse_id?: string;
  date_from?: string; // YYYY-MM-DD
  date_to?: string;   // YYYY-MM-DD
  page?: number;
  limit?: number;
  sort?: string;      // e.g. "created_at:desc"
};
