import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { usePostSuppliers, usePutSuppliers } from '@/app/api/supplier/useSupplierApi';
import type { Supplier, CreateSupplierData, UpdateSupplierData } from '@/app/api/supplier/type';
import { useToast } from '@/shared/hooks/useToast';

export type SupplierFormMode = 'create' | 'edit';

interface UseFormSuppliersParams {
  mode: SupplierFormMode;
  supplier?: Supplier | null;
  onSuccess?: () => void;
}

export const useFormSuppliers = ({
  mode,
  supplier,
  onSuccess,
}: UseFormSuppliersParams) => {
  const toast = useToast();

  const form = useForm<CreateSupplierData>({
    defaultValues: {
      name: '',
      contact_person: '',
      contact_email: '',
      contact_phone: '',
      address: '',
    },
  });

  const isEdit = mode === 'edit';

  const postMutation = usePostSuppliers();
  const putMutation = usePutSuppliers();

  const isSubmitting = postMutation.isPending || putMutation.isPending;

  // isi form kalau edit
  useEffect(() => {
    if (isEdit && supplier) {
      form.reset({
        name: supplier.name,
        contact_person: supplier.contact_person,
        contact_email: supplier.contact_email,
        contact_phone: supplier.contact_phone,
        address: supplier.address,
      });
    } else {
      form.reset({
        name: '',
        contact_person: '',
        contact_email: '',
        contact_phone: '',
        address: '',
      });
    }
  }, [isEdit, supplier, form]);

  const handleSubmit = async (values: CreateSupplierData) => {
    try {
      if (isEdit && supplier) {
        const payload: UpdateSupplierData = {
          name: values.name,
          contact_person: values.contact_person,
          contact_email: values.contact_email,
          contact_phone: values.contact_phone,
          address: values.address,
        };

        await putMutation.mutateAsync({ id: supplier.id, data: payload });
        toast.success('Supplier updated successfully');
      } else {
        await postMutation.mutateAsync(values);
        toast.success('Supplier created successfully');
      }

      onSuccess?.();
    } catch (err: any) {
      const msg =
        err?.response?.data?.message ||
        (isEdit ? 'Failed to update supplier' : 'Failed to create supplier');
      toast.error(msg);
      console.error('Supplier form error:', err);
    }
  };

  return {
    form,
    onSubmit: form.handleSubmit(handleSubmit),
    isSubmitting,
    isLoadingSupplier: false, // kalau nanti mau fetch detail by id, tinggal ganti ini
  };
};
