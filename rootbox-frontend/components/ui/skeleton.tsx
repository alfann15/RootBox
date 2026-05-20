"use client";

import { cn } from "@/lib/utils";

/**
 * Skeleton placeholder dengan animasi pulse.
 * Pakai untuk loading state ganti spinner.
 */
export function Skeleton({
  className,
  ...props
}: React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn(
        "animate-pulse rounded-md bg-slate-200 dark:bg-slate-700",
        className
      )}
      {...props}
    />
  );
}

/** Skeleton untuk file/folder card di grid view. */
export function FileCardSkeleton() {
  return (
    <div className="flex flex-col rounded-xl border border-slate-200 bg-white p-3 dark:border-slate-700 dark:bg-slate-800">
      <Skeleton className="aspect-square rounded-lg" />
      <Skeleton className="mt-2 h-4 w-3/4" />
      <Skeleton className="mt-1 h-3 w-1/2" />
    </div>
  );
}

/** Grid of file card skeletons. */
export function FileGridSkeleton({ count = 12 }: { count?: number }) {
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
      {Array.from({ length: count }).map((_, i) => (
        <FileCardSkeleton key={i} />
      ))}
    </div>
  );
}

/** Skeleton row untuk file list view. */
export function FileRowSkeleton() {
  return (
    <tr className="border-b border-slate-200 dark:border-slate-700">
      <td className="px-4 py-3">
        <div className="flex items-center gap-3">
          <Skeleton className="h-8 w-8 rounded" />
          <Skeleton className="h-4 w-40" />
        </div>
      </td>
      <td className="hidden px-4 py-3 sm:table-cell">
        <Skeleton className="h-3 w-16" />
      </td>
      <td className="hidden px-4 py-3 md:table-cell">
        <Skeleton className="h-3 w-20" />
      </td>
      <td className="hidden px-4 py-3 lg:table-cell">
        <Skeleton className="h-3 w-12" />
      </td>
      <td className="px-4 py-3">
        <Skeleton className="ml-auto h-4 w-4" />
      </td>
    </tr>
  );
}

/** Skeleton table untuk list view. */
export function FileListSkeleton({ count = 8 }: { count?: number }) {
  return (
    <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
      <table className="w-full text-left text-sm">
        <thead className="border-b border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-900/50">
          <tr>
            <th className="px-4 py-3">
              <Skeleton className="h-3 w-12" />
            </th>
            <th className="hidden px-4 py-3 sm:table-cell">
              <Skeleton className="h-3 w-12" />
            </th>
            <th className="hidden px-4 py-3 md:table-cell">
              <Skeleton className="h-3 w-16" />
            </th>
            <th className="hidden px-4 py-3 lg:table-cell">
              <Skeleton className="h-3 w-12" />
            </th>
            <th className="px-4 py-3"></th>
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: count }).map((_, i) => (
            <FileRowSkeleton key={i} />
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** Skeleton untuk row table user (di admin). */
export function TableRowSkeleton({ cols = 5 }: { cols?: number }) {
  return (
    <tr className="border-b border-slate-200 dark:border-slate-700">
      {Array.from({ length: cols }).map((_, i) => (
        <td key={i} className="px-4 py-3">
          <Skeleton className="h-4 w-full" />
        </td>
      ))}
    </tr>
  );
}
