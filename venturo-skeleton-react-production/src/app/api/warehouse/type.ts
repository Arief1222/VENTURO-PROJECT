// src/app/api/warehouse/type.ts

export interface Warehouse {
  id: string;
  name: string;
  address?: string;
  chief_id?: string | null;          // FK ke users.id
  chief_name?: string | null;        // optional: buat tampilan
  google_maps_link?: string | null;

  created_at: string;
  updated_at: string;
}

export interface CreateWarehouseData {
  name: string;
  address?: string;
  chief_id?: string | null;
  google_maps_link?: string | null;
}

export interface UpdateWarehouseData {
  name?: string;
  address?: string;
  chief_id?: string | null;
  google_maps_link?: string | null;
}

export interface ListWarehousesParams {
  page?: number;
  limit?: number;
  search?: string;
}
