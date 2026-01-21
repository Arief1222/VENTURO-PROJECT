// src/app/api/suppliers/type.ts

export interface Supplier {
  id: string;
  name: string;
  contact_person: string;
  contact_email: string;
  contact_phone: string;
  address: string;
  created_at: string;
  updated_at: string;
}

export interface CreateSupplierData {
  name: string;
  contact_person: string;
  contact_email: string;
  contact_phone: string;
  address: string;
}

export interface UpdateSupplierData {
  name?: string;
  contact_person?: string;
  contact_email?: string;
  contact_phone?: string;
  address?: string;
}

export interface ListSuppliersParams {
  page?: number;
  limit?: number;
  search?: string; // optional: filter by name/contact
}
