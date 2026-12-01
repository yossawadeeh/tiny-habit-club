import { Button } from "@/components/button";
import { formatCurrency } from "@/lib/format-currency";
import { type CartItem } from "../types/cart-item";

export interface CartLineItemProps {
  item: CartItem;
  onRemove: (productId: string) => void;
}

export function CartLineItem({ item, onRemove }: CartLineItemProps) {
  return (
    <li className="flex items-center justify-between gap-4 rounded border p-4">
      <div>
        <p className="font-medium">{item.name}</p>
        <p className="text-sm">
          {formatCurrency(item.unitPrice)} × {item.quantity}
        </p>
      </div>
      <div className="flex items-center gap-3">
        <p className="font-medium">{formatCurrency(item.unitPrice * item.quantity)}</p>
        <Button
          intent="ghost"
          size="sm"
          aria-label={`ลบ ${item.name} ออกจากตะกร้า`}
          onClick={() => {
            onRemove(item.productId);
          }}
        >
          ลบ
        </Button>
      </div>
    </li>
  );
}
