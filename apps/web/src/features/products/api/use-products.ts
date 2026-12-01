import { useQuery } from "@tanstack/react-query";
import { fetchProducts } from "./products-api";

// Query-key factory (fetching-decision.md): all keys for this feature come
// from here — mutations invalidate through it, never inline string keys.
export const productKeys = {
  all: ["products"] as const,
  list: () => [...productKeys.all, "list"] as const,
};

export function useProducts() {
  const query = useQuery({ queryKey: productKeys.list(), queryFn: fetchProducts });
  return {
    products: query.data ?? [],
    isLoading: query.isPending,
    error: query.isError ? "โหลดรายการสินค้าไม่สำเร็จ กรุณาลองใหม่" : null,
    reload: () => query.refetch(),
  };
}
