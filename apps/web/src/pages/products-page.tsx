import { Button } from "@/components/button";
import { ProductList, useProducts } from "@/features/products";
import { useCart } from "@/features/cart";

/**
 * Route-level page: composes feature components (products list + cart store).
 * Business logic stays inside the features; this page only wires them together
 * — that wiring is why products never imports cart directly.
 */
export function ProductsPage() {
  const { products, isLoading, error, reload } = useProducts();
  const { addItem } = useCart();

  return (
    <main className="mx-auto max-w-xl p-4">
      <h1 className="mb-4 text-2xl font-semibold">สินค้า</h1>

      {isLoading ? (
        <ul aria-label="กำลังโหลดรายการสินค้า" className="flex flex-col gap-3">
          {[1, 2, 3].map((skeleton) => (
            <li key={skeleton} className="h-24 animate-pulse rounded bg-neutral-200" />
          ))}
        </ul>
      ) : error ? (
        <div role="alert" className="rounded border p-4">
          <p>{error}</p>
          <Button intent="ghost" onClick={reload} className="mt-2">
            ลองใหม่
          </Button>
        </div>
      ) : (
        <ProductList
          products={products}
          onAddToCart={(product) => {
            addItem({ productId: product.id, name: product.name, unitPrice: product.price });
          }}
        />
      )}
    </main>
  );
}
