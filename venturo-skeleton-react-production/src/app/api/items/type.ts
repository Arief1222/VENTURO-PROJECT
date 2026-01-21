/** Item types */

export interface Item {
  id: string;
  name: string;
  description?: string;
  price: number;
  image_url?: string;
  detail_url?: string | null;
  detail_file_url?: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateItemData {
  name: string;
  description?: string;
  price: number;
  image?: File | null; // jika upload dari frontend
}

export interface UpdateItemData {
  name?: string;
  description?: string;
  price?: number;
  image?: File | null;
}

export interface ListItemsParams {
  page?: number;
  limit?: number;
  search?: string; // optional filter
}
