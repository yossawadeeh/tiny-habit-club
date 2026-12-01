/**
 * Shared type: the API product shape is consumed by the products feature (list)
 * and referenced by the shared service layer, so it lives in top-level types/.
 */
export interface Product {
  id: string;
  name: string;
  price: number;
  imageUrl: string | null;
}
