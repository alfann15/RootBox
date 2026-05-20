"use client";

import Link from "next/link";
import { useState } from "react";
import { ChevronRightIcon, HomeIcon } from "lucide-react";
import type { BreadcrumbItem } from "@/types/api";
import { cn } from "@/lib/utils";

interface BreadcrumbProps {
  items: BreadcrumbItem[];
  onFileDroppedToFolder?: (fileId: string, folderId: string | null) => void;
  onFolderDroppedToFolder?: (folderId: string, targetFolderId: string | null) => void;
}

export function Breadcrumb({
  items,
  onFileDroppedToFolder,
  onFolderDroppedToFolder,
}: BreadcrumbProps) {
  return (
    <nav className="flex items-center gap-1 text-sm" aria-label="Breadcrumb">
      {items.map((item, idx) => {
        const isLast = idx === items.length - 1;
        return (
          <div key={`${item.id || "root"}-${idx}`} className="flex items-center gap-1">
            {idx > 0 && <ChevronRightIcon className="h-4 w-4 text-slate-400" />}
            {isLast ? (
              <span className="font-semibold text-slate-900 dark:text-white">
                {idx === 0 ? <HomeIcon className="h-4 w-4 inline -mt-0.5" /> : item.name}
              </span>
            ) : (
              <BreadcrumbLink
                item={item}
                isHome={idx === 0}
                onFileDropped={onFileDroppedToFolder}
                onFolderDropped={onFolderDroppedToFolder}
              />
            )}
          </div>
        );
      })}
    </nav>
  );
}

function BreadcrumbLink({
  item,
  isHome,
  onFileDropped,
  onFolderDropped,
}: {
  item: BreadcrumbItem;
  isHome: boolean;
  onFileDropped?: (fileId: string, folderId: string | null) => void;
  onFolderDropped?: (folderId: string, targetFolderId: string | null) => void;
}) {
  const [isDragOver, setIsDragOver] = useState(false);
  const href = item.id ? `/files?folder=${item.id}` : "/files";

  const handleDragEnter = (e: React.DragEvent) => {
    if (
      e.dataTransfer.types.includes("application/x-rootbox-file") ||
      e.dataTransfer.types.includes("application/x-rootbox-folder")
    ) {
      e.preventDefault();
      setIsDragOver(true);
    }
  };
  const handleDragOver = (e: React.DragEvent) => {
    if (
      e.dataTransfer.types.includes("application/x-rootbox-file") ||
      e.dataTransfer.types.includes("application/x-rootbox-folder")
    ) {
      e.preventDefault();
      e.dataTransfer.dropEffect = "move";
    }
  };
  const handleDragLeave = () => setIsDragOver(false);
  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(false);
    const fileId = e.dataTransfer.getData("application/x-rootbox-file");
    const folderId = e.dataTransfer.getData("application/x-rootbox-folder");
    if (fileId && onFileDropped) {
      onFileDropped(fileId, item.id);
    } else if (folderId && onFolderDropped && folderId !== item.id) {
      onFolderDropped(folderId, item.id);
    }
  };

  return (
    <Link
      href={href}
      onDragEnter={handleDragEnter}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
      className={cn(
        "rounded px-2 py-1 transition",
        isDragOver
          ? "bg-blue-100 text-blue-700 ring-2 ring-blue-500/30 dark:bg-blue-900/30 dark:text-blue-300"
          : "text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700 dark:hover:text-white"
      )}
    >
      {isHome ? <HomeIcon className="h-4 w-4 inline -mt-0.5" /> : item.name}
    </Link>
  );
}
