export type StockAdjustmentStatus =
  | 'DRAFT'
  | 'SUBMITTED'
  | 'APPROVED'
  | 'REJECTED';

export type StockAdjustmentItemPayload = {
  item_id: string;
  stock_system: number;
  stock_physical: number;
  reason?: string;
  note?: string;
};

export type CreateDraftPayload = {
  warehouse_id: string;
  reason?: string;
  note?: string;
  items: StockAdjustmentItemPayload[];
};

export type UpdateDraftPayload = {
  reason?: string;
  note?: string;
  items: StockAdjustmentItemPayload[];
};

export type RejectPayload = { reason: string };

// response shape (biar aman)
export type ApiListResponse<T> = { data: T[] };
export type ApiSingleResponse<T> = { data: T };
