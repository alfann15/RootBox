"use client";

import {
  XIcon,
  Trash2Icon,
  FolderInputIcon,
  DownloadIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";

interface BulkActionBarProps {
  selectedCount: number;
  onClear: () => void;
  onDelete: () => void;
  onMove: () => void;
  onDownload?: () => void;
}

/**
 * Floating action bar yang muncul saat ada file dipilih.
 * Tampil di bottom-center dengan animasi slide-up.
 */
export function BulkActionBar({
  selectedCount,
  onClear,
  onDelete,
  onMove,
  onDownload,
}: BulkActionBarProps) {
  if (selectedCount === 0) return null;

  return (
    <div
      className={cn(
        "fixed bottom-4 left-1/2 z-30 flex -translate-x-1/2 items-center gap-2 rounded-2xl border border-slate-200 bg-white px-3 py-2 shadow-2xl",
        "dark:border-slate-700 dark:bg-slate-800",
        "animate-in slide-in-from-bottom-4"
      )}
    >
      <button
        onClick={onClear}
        className="rounded-md p-1.5 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-700"
        aria-label="Clear selection"
      >
        <XIcon className="h-4 w-4" />
      </button>

      <span className="px-2 text-sm font-medium text-slate-700 dark:text-slate-200">
        {selectedCount} selected
      </span>

      <div className="h-5 w-px bg-slate-300 dark:bg-slate-600" />

      {onDownload && (
        <ActionButton
          icon={<DownloadIcon className="h-4 w-4" />}
          label="Download"
          onClick={onDownload}
        />
      )}
      <ActionButton
        icon={<FolderInputIcon className="h-4 w-4" />}
        label="Move"
        onClick={onMove}
      />
      <ActionButton
        icon={<Trash2Icon className="h-4 w-4" />}
        label="Delete"
        onClick={onDelete}
        danger
      />
    </div>
  );
}

function ActionButton({
  icon,
  label,
  onClick,
  danger,
}: {
  icon: React.ReactNode;
  label: string;
  onClick: () => void;
  danger?: boolean;
}) {
  return (
    <button
      onClick={onClick}
      className={cn(
        "flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition",
        danger
          ? "text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/30"
          : "text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-700"
      )}
    >
      {icon}
      {label}
    </button>
  );
}
