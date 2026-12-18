import { type HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export type SkeletonProps = HTMLAttributes<HTMLDivElement>;

/** Placeholder block shown while loading (PRD 6.2 "กำลังโหลด"). */
export function Skeleton({ className, ...props }: SkeletonProps) {
  return (
    <div
      aria-hidden="true"
      className={cn(
        "animate-pulse rounded-input bg-line-soft motion-reduce:animate-none",
        className,
      )}
      {...props}
    />
  );
}

/** Card-shaped skeleton matching the Home club card. */
export function CardSkeleton() {
  return (
    <div className="flex flex-col gap-4 rounded-card border-[1.5px] border-dashed border-line bg-card p-5">
      <div className="flex items-center gap-3.5">
        <Skeleton className="size-[52px]" />
        <div className="flex flex-1 flex-col gap-2">
          <Skeleton className="h-4 w-2/3" />
          <Skeleton className="h-3 w-1/3" />
        </div>
      </div>
      <Skeleton className="h-8 w-1/4" />
      <Skeleton className="h-2.5 w-full rounded-full" />
      <Skeleton className="h-12 w-full rounded-full" />
    </div>
  );
}
