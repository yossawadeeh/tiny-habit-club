import { CartLineItem, DiscountForm, useCart } from "@/features/cart";
import { formatCurrency } from "@/lib/format-currency";

/** Route-level page: composes the cart feature's components + store. */
export function CartPage() {
  const { items, removeItem, subtotal } = useCart();

  return (
    <main className="mx-auto max-w-xl p-4">
      <h1 className="mb-4 text-2xl font-semibold">ตะกร้าสินค้า</h1>

      {items.length === 0 ? (
        <p className="rounded border border-dashed p-8 text-center">
          ตะกร้ายังว่างอยู่ — ไปเลือกสินค้าที่หน้าสินค้าก่อนนะ
        </p>
      ) : (
        <>
          <ul className="flex flex-col gap-3">
            {items.map((item) => (
              <CartLineItem key={item.productId} item={item} onRemove={removeItem} />
            ))}
          </ul>
          <p className="my-4 text-right font-semibold">รวม {formatCurrency(subtotal)}</p>
          <DiscountForm
            onApply={() => {
              // discount application call goes through src/service when the BE endpoint lands
            }}
          />
        </>
      )}
    </main>
  );
}
