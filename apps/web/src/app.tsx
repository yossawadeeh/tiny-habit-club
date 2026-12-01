import { BrowserRouter, Link, Route, Routes } from "react-router-dom";
import { CartProvider } from "@/features/cart";
import { CartPage } from "@/pages/cart-page";
import { ProductsPage } from "@/pages/products-page";

/**
 * Multi-page app on plain Vite (no framework) → react-router per
 * routing-decision.md case 3. CartProvider is mounted at app level so both
 * pages can compose the cart feature without cross-feature imports.
 */
export function App() {
  return (
    <BrowserRouter>
      <CartProvider>
        <nav aria-label="เมนูหลัก" className="mx-auto flex max-w-xl gap-4 p-4">
          <Link to="/" className="flex min-h-touch items-center underline">
            สินค้า
          </Link>
          <Link to="/cart" className="flex min-h-touch items-center underline">
            ตะกร้า
          </Link>
        </nav>
        <Routes>
          <Route path="/" element={<ProductsPage />} />
          <Route path="/cart" element={<CartPage />} />
        </Routes>
      </CartProvider>
    </BrowserRouter>
  );
}
