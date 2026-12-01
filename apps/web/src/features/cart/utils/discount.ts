import { z } from "zod";

/**
 * Discount code form schema — zod is the single source of truth for
 * validation; the form type is derived with z.infer, never hand-written
 * (forms-decision.md).
 */
export const discountCodeSchema = z.object({
  code: z
    .string()
    .trim()
    .toUpperCase()
    .min(1, "กรุณากรอกรหัสส่วนลด")
    .regex(/^[A-Z0-9]{4,12}$/, "รหัสส่วนลดต้องเป็นตัวอักษร A-Z หรือตัวเลข ยาว 4-12 ตัว"),
});

export type DiscountCodeForm = z.infer<typeof discountCodeSchema>;
