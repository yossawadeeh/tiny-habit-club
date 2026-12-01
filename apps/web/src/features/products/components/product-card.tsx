import { Button } from "@/components/button";
import { formatCurrency } from "@/lib/format-currency";
import { type Product } from "@/types/product";

export interface ProductCardProps {
  product: Product;
  /**
   * Adding to cart is wired by the page layer — products must not import the
   * cart feature directly (no cross-feature imports).
   */
  onAddToCart: (product: Product) => void;
}

export function ProductCard({ product, onAddToCart }: ProductCardProps) {
  return (
    <li className="flex items-center gap-4 rounded border p-4">
      {product.imageUrl ? (
        <img src={product.imageUrl} alt="" className="size-16 rounded object-cover" />
      ) : (
        <div aria-hidden className="size-16 rounded bg-neutral-200" />
      )}
      <div className="flex-1">
        <p className="font-medium">{product.name}</p>
        <p className="text-sm">{formatCurrency(product.price)}</p>
      </div>
      <Button
        intent="primary"
        size="sm"
        aria-label={`หยิบ ${product.name} ใส่ตะกร้า`}
        onClick={() => {
          onAddToCart(product);
        }}
      >
        หยิบใส่ตะกร้า
      </Button>
    </li>
  );
}
