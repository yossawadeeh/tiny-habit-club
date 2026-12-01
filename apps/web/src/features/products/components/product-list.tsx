import { ProductCard } from "./product-card";
import { type Product } from "@/types/product";

export interface ProductListProps {
  products: Product[];
  onAddToCart: (product: Product) => void;
}

export function ProductList({ products, onAddToCart }: ProductListProps) {
  if (products.length === 0) {
    return (
      <p className="rounded border border-dashed p-8 text-center">
        ยังไม่มีสินค้าในร้านตอนนี้ กลับมาดูใหม่เร็ว ๆ นี้
      </p>
    );
  }

  return (
    <ul className="flex flex-col gap-3">
      {products.map((product) => (
        <ProductCard key={product.id} product={product} onAddToCart={onAddToCart} />
      ))}
    </ul>
  );
}
