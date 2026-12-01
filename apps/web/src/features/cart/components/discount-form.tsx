import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@/components/button";
import { discountCodeSchema, type DiscountCodeForm } from "../utils/discount";

export interface DiscountFormProps {
  onApply: (form: DiscountCodeForm) => void;
}

/**
 * Form → react-hook-form + zodResolver (forms-decision.md case 2); the zod
 * schema stays the single source of validation truth via z.infer.
 */
export function DiscountForm({ onApply }: DiscountFormProps) {
  const [appliedCode, setAppliedCode] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<DiscountCodeForm>({ resolver: zodResolver(discountCodeSchema) });

  const onValid = (form: DiscountCodeForm) => {
    setAppliedCode(form.code);
    onApply(form);
  };

  const codeError = errors.code?.message;

  return (
    <form onSubmit={handleSubmit(onValid)} noValidate className="flex flex-col gap-2">
      <label htmlFor="discount-code" className="font-medium">
        รหัสส่วนลด
      </label>
      <div className="flex gap-2">
        <input
          id="discount-code"
          {...register("code")}
          aria-invalid={codeError !== undefined}
          aria-describedby={codeError ? "discount-code-error" : undefined}
          className="min-h-touch flex-1 rounded border px-3"
        />
        <Button type="submit" intent="primary" size="md">
          ใช้โค้ด
        </Button>
      </div>
      {codeError ? (
        <p id="discount-code-error" role="alert" className="text-sm">
          {codeError}
        </p>
      ) : null}
      {appliedCode ? (
        <p role="status" className="text-sm">
          ใช้รหัสส่วนลด {appliedCode} แล้ว
        </p>
      ) : null}
    </form>
  );
}
