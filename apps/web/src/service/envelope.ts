/**
 * Response envelope of the API (go-banana engine/base, ADR 0003).
 * Errors are read by toApiError in ./api-error.ts.
 */
export interface ItemEnvelope<T> {
  apiVersion: string;
  data: { item: T };
}

export interface ItemsEnvelope<T> {
  apiVersion: string;
  data: { items: T[] };
}
