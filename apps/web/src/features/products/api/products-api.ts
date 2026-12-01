import { api } from "@/service/api";
import { type Product } from "@/types/product";

export async function fetchProducts(): Promise<Product[]> {
  const response = await api.get<Product[]>("/products");
  return response.data;
}
