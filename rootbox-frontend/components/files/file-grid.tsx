"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { MoreVerticalIcon, CheckCircleIcon } from "lucide-react";
import type { FolderItem, FileItem } from "@/types/api";
import { FileTypeIcon, FolderTypeIcon } from "./file-icon";
import { AuthImage } from "@/components/ui/auth-image";
import { formatBytes, formatRelativeTime, truncate, cn } from "@/lib/utils";
import type { GridSize } from "./toolbar";

interface FileGridProps {
  folders: FolderItem[];
  files: FileItem[];
  gridSize?: GridSize;
  selectedIds: Set<string>;
  onFilePreview: (file: FileItem) => void;
  onFolderContextMenu: (e: React.MouseEvent, folder: FolderItem) => void;
  onFileContextMenu: (e: React.MouseEvent, file: FileItem) => void;
  onFolderMenuClick: (e: React.MouseEvent, folder: FolderItem) => void;
  onFileMenuClick: (e: React.MouseEvent, file: FileItem) => void;
  onMoveFileToFolder: (fileId: string, targetFolderId: string) => void;
  onMoveFolderToFolder: (folderId: string, targetFolderId: string) => void;
  onToggleSelect: (fileId: string, e?: React.MouseEvent) => void;
}

const sizeConfig = {
  small: {
    grid: "grid-cols-3 gap-2 sm:grid-cols-5 md:grid-cols-7 lg:grid-cols-9 xl:grid-cols-12",
    folderIcon: 32,
    fileIcon: 32,
    cardPad: "p-2",
    fontSize: "text-xs",
    truncateLen: 14,
    showMeta: false,
  },
  medium: {
    grid: "grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6",
    folderIcon: 48,
    fileIcon: 48,
    cardPad: "p-3",
    fontSize: "text-sm",
    truncateLen: 20,
    showMeta: true,
  },
  large: {
    grid: "grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-3 xl:grid-cols-4",
    folderIcon: 72,
    fileIcon: 72,
    cardPad: "p-4",
    fontSize: "text-base",
    truncateLen: 30,
    showMeta: true,
  },
} as const;

export function FileGrid({
  folders,
  files,
  gridSize = "medium",
  selectedIds,
  onFilePreview,
  onFolderContextMenu,
  onFileContextMenu,
  onFolderMenuClick,
  onFileMenuClick,
  onMoveFileToFolder,
  onMoveFolderToFolder,
  onToggleSelect,
}: FileGridProps) {
  const router = useRouter();
  const cfg = sizeConfig[gridSize];

  return (
    <div className={cn("grid", cfg.grid)}>
      {folders.map((f) => (
        <FolderCard
          key={f.id}
          folder={f}
          cfg={cfg}
          onOpen={() => router.push(`/files?folder=${f.id}`)}
          onContextMenu={(e) => onFolderContextMenu(e, f)}
          onMenuClick={(e) => onFolderMenuClick(e, f)}
          onFileDropped={(fileId) => onMoveFileToFolder(fileId, f.id)}
          onFolderDropped={(folderId) => onMoveFolderToFolder(folderId, f.id)}
        />
      ))}
      {files.map((file) => (
        <FileCard
          key={file.id}
          file={file}
          cfg={cfg}
          selected={selectedIds.has(file.id)}
          hasAnySelection={selectedIds.size > 0}
          onPreview={() => onFilePreview(file)}
          onContextMenu={(e) => onFileContextMenu(e, file)}
          onMenuClick={(e) => onFileMenuClick(e, file)}
          onToggleSelect={(e) => onToggleSelect(file.id, e)}
        />
      ))}
    </div>
  );
}

type SizeCfg = (typeof sizeConfig)[GridSize];

function FolderCard({
  folder,
  cfg,
  onOpen,
  onContextMenu,
  onMenuClick,
  onFileDropped,
  onFolderDropped,
}: {
  folder: FolderItem;
  cfg: SizeCfg;
  onOpen: () => void;
  onContextMenu: (e: React.MouseEvent) => void;
  onMenuClick: (e: React.MouseEvent) => void;
  onFileDropped: (fileId: string) => void;
  onFolderDropped: (folderId: string) => void;
}) {
  const [isDragOver, setIsDragOver] = useState(false);

  return (
    <div
      onDoubleClick={onOpen}
      onContextMenu={onContextMenu}
      draggable
      onDragStart={(e) => {
        e.dataTransfer.setData("application/x-rootbox-folder", folder.id);
        e.dataTransfer.effectAllowed = "move";
      }}
      onDragEnter={(e) => {
        if (
          e.dataTransfer.types.includes("application/x-rootbox-file") ||
          e.dataTransfer.types.includes("application/x-rootbox-folder")
        ) {
          // Don't highlight if dragging this folder onto itself
          const draggedFolderID = e.dataTransfer.getData(
            "application/x-rootbox-folder"
          );
          if (draggedFolderID && draggedFolderID === folder.id) return;
          e.preventDefault();
          setIsDragOver(true);
        }
      }}
      onDragOver={(e) => {
        if (
          e.dataTransfer.types.includes("application/x-rootbox-file") ||
          e.dataTransfer.types.includes("application/x-rootbox-folder")
        ) {
          e.preventDefault();
          e.dataTransfer.dropEffect = "move";
        }
      }}
      onDragLeave={() => setIsDragOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setIsDragOver(false);
        const fileId = e.dataTransfer.getData("application/x-rootbox-file");
        const folderID = e.dataTransfer.getData("application/x-rootbox-folder");
        if (fileId) {
          onFileDropped(fileId);
        } else if (folderID && folderID !== folder.id) {
          onFolderDropped(folderID);
        }
      }}
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === "Enter") onOpen();
      }}
      className={cn(
        "group relative flex cursor-pointer flex-col rounded-xl border bg-white transition focus:outline-none focus:ring-2 focus:ring-blue-500/20 active:cursor-grabbing dark:bg-slate-800",
        cfg.cardPad,
        isDragOver
          ? "border-blue-500 bg-blue-50 ring-2 ring-blue-500/30 dark:border-blue-400 dark:bg-blue-900/20"
          : "border-slate-200 hover:border-blue-300 hover:shadow-md focus:border-blue-500 dark:border-slate-700 dark:hover:border-blue-700"
      )}
    >
      <button
        onClick={onMenuClick}
        className="absolute right-1 top-1 z-10 rounded-md bg-white/90 p-1 text-slate-400 backdrop-blur transition hover:bg-slate-100 hover:text-slate-700 sm:opacity-0 sm:group-hover:opacity-100 sm:focus:opacity-100 dark:bg-slate-800/90 dark:hover:bg-slate-700"
        aria-label="Folder menu"
      >
        <MoreVerticalIcon className="h-4 w-4" />
      </button>

      <div
        className={cn(
          "flex aspect-square items-center justify-center overflow-hidden rounded-lg bg-gradient-to-br transition",
          isDragOver
            ? "from-blue-100 to-blue-200/50 dark:from-blue-500/20 dark:to-blue-700/20"
            : "from-amber-50 to-amber-100/50 dark:from-amber-500/10 dark:to-amber-700/10"
        )}
      >
        <FolderTypeIcon size={cfg.folderIcon * 1.5} />
      </div>

      <div className="mt-2 min-w-0 text-center">
        <p
          className={cn("truncate font-medium text-slate-900 dark:text-white", cfg.fontSize)}
          title={folder.name}
        >
          {truncate(folder.name, cfg.truncateLen)}
        </p>
        {cfg.showMeta && (
          <p className="text-xs text-slate-500">
            {(folder.files_count || 0) + (folder.subfolders_count || 0)} items
          </p>
        )}
      </div>
    </div>
  );
}

function FileCard({
  file,
  cfg,
  selected,
  hasAnySelection,
  onPreview,
  onContextMenu,
  onMenuClick,
  onToggleSelect,
}: {
  file: FileItem;
  cfg: SizeCfg;
  selected: boolean;
  hasAnySelection: boolean;
  onPreview: () => void;
  onContextMenu: (e: React.MouseEvent) => void;
  onMenuClick: (e: React.MouseEvent) => void;
  onToggleSelect: (e: React.MouseEvent) => void;
}) {
  return (
    <div
      onDoubleClick={onPreview}
      onContextMenu={onContextMenu}
      draggable
      onDragStart={(e) => {
        e.dataTransfer.setData("application/x-rootbox-file", file.id);
        e.dataTransfer.effectAllowed = "move";
      }}
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === "Enter") onPreview();
      }}
      className={cn(
        "group relative flex cursor-pointer flex-col rounded-xl border bg-white transition focus:outline-none focus:ring-2 focus:ring-blue-500/20 active:cursor-grabbing dark:bg-slate-800",
        cfg.cardPad,
        selected
          ? "border-blue-500 ring-2 ring-blue-500/30 dark:border-blue-400"
          : "border-slate-200 hover:border-blue-300 hover:shadow-md focus:border-blue-500 dark:border-slate-700 dark:hover:border-blue-700"
      )}
    >
      {/* Selection checkbox - tampil di hover, atau selalu kalau ada selection aktif */}
      <button
        onClick={(e) => {
          e.stopPropagation();
          onToggleSelect(e);
        }}
        className={cn(
          "absolute left-1 top-1 z-10 flex h-6 w-6 items-center justify-center rounded-full border-2 transition",
          selected
            ? "border-blue-500 bg-blue-500 text-white opacity-100"
            : hasAnySelection
            ? "border-slate-300 bg-white/90 text-transparent opacity-100 backdrop-blur hover:border-blue-400 dark:border-slate-600 dark:bg-slate-800/90"
            : "border-slate-300 bg-white/80 text-transparent opacity-0 backdrop-blur hover:border-blue-400 hover:opacity-100 group-hover:opacity-100 dark:border-slate-600 dark:bg-slate-800/80"
        )}
        aria-label={selected ? "Deselect" : "Select"}
      >
        {selected && <CheckCircleIcon className="h-4 w-4" />}
      </button>

      <button
        onClick={onMenuClick}
        className="absolute right-1 top-1 z-10 rounded-md bg-white/90 p-1 text-slate-500 backdrop-blur transition hover:bg-slate-100 hover:text-slate-700 sm:opacity-0 sm:group-hover:opacity-100 sm:focus:opacity-100 dark:bg-slate-800/90 dark:hover:bg-slate-700"
        aria-label="File menu"
      >
        <MoreVerticalIcon className="h-4 w-4" />
      </button>

      <div className="flex aspect-square items-center justify-center overflow-hidden rounded-lg bg-slate-100 dark:bg-slate-700/50">
        {file.has_thumbnail ? (
          <AuthImage
            url={`/files/${file.id}/thumbnail`}
            alt={file.filename}
            className="h-full w-full object-cover"
            fallback={<FileTypeIcon mime={file.mime_type} size={cfg.fileIcon} />}
          />
        ) : (
          <FileTypeIcon mime={file.mime_type} size={cfg.fileIcon} />
        )}
      </div>

      <div className="mt-2 min-w-0">
        <p
          className={cn("truncate font-medium text-slate-900 dark:text-white", cfg.fontSize)}
          title={file.filename}
        >
          {file.filename}
        </p>
        {cfg.showMeta && (
          <p className="text-xs text-slate-500">
            {formatBytes(file.size)} · {formatRelativeTime(file.created_at)}
          </p>
        )}
      </div>
    </div>
  );
}
