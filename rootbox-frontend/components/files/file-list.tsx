"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { MoreVerticalIcon } from "lucide-react";
import type { FolderItem, FileItem } from "@/types/api";
import { FileTypeIcon, FolderTypeIcon } from "./file-icon";
import { AuthImage } from "@/components/ui/auth-image";
import { formatBytes, formatRelativeTime, cn } from "@/lib/utils";

interface FileListProps {
  folders: FolderItem[];
  files: FileItem[];
  selectedIds: Set<string>;
  onFilePreview: (file: FileItem) => void;
  onFolderContextMenu: (e: React.MouseEvent, folder: FolderItem) => void;
  onFileContextMenu: (e: React.MouseEvent, file: FileItem) => void;
  onFolderMenuClick: (e: React.MouseEvent, folder: FolderItem) => void;
  onFileMenuClick: (e: React.MouseEvent, file: FileItem) => void;
  onMoveFileToFolder: (fileId: string, targetFolderId: string) => void;
  onToggleSelect: (fileId: string, e?: React.MouseEvent) => void;
  onToggleSelectAll: () => void;
}

export function FileList({
  folders,
  files,
  selectedIds,
  onFilePreview,
  onFolderContextMenu,
  onFileContextMenu,
  onFolderMenuClick,
  onFileMenuClick,
  onMoveFileToFolder,
  onToggleSelect,
  onToggleSelectAll,
}: FileListProps) {
  const router = useRouter();
  const allSelected = files.length > 0 && files.every((f) => selectedIds.has(f.id));
  const someSelected = files.some((f) => selectedIds.has(f.id));

  return (
    <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
      <table className="w-full text-left text-sm">
        <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wider text-slate-500 dark:border-slate-700 dark:bg-slate-900/50 dark:text-slate-400">
          <tr>
            <th className="w-10 px-4 py-3">
              <input
                type="checkbox"
                checked={allSelected}
                ref={(el) => {
                  if (el) el.indeterminate = someSelected && !allSelected;
                }}
                onChange={onToggleSelectAll}
                className="h-4 w-4 cursor-pointer rounded border-slate-300 text-blue-600 focus:ring-blue-500"
                aria-label="Select all"
              />
            </th>
            <th className="px-4 py-3">Name</th>
            <th className="hidden px-4 py-3 sm:table-cell">Size</th>
            <th className="hidden px-4 py-3 md:table-cell">Modified</th>
            <th className="hidden px-4 py-3 lg:table-cell">Type</th>
            <th className="px-4 py-3 text-right">Actions</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-200 dark:divide-slate-700">
          {folders.map((folder) => (
            <FolderRow
              key={folder.id}
              folder={folder}
              onOpen={() => router.push(`/files?folder=${folder.id}`)}
              onContextMenu={(e) => onFolderContextMenu(e, folder)}
              onMenuClick={(e) => onFolderMenuClick(e, folder)}
              onFileDropped={(fileId) => onMoveFileToFolder(fileId, folder.id)}
            />
          ))}
          {files.map((file) => (
            <FileRow
              key={file.id}
              file={file}
              selected={selectedIds.has(file.id)}
              onPreview={() => onFilePreview(file)}
              onContextMenu={(e) => onFileContextMenu(e, file)}
              onMenuClick={(e) => onFileMenuClick(e, file)}
              onToggleSelect={(e) => onToggleSelect(file.id, e)}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}

function FolderRow({
  folder,
  onOpen,
  onContextMenu,
  onMenuClick,
  onFileDropped,
}: {
  folder: FolderItem;
  onOpen: () => void;
  onContextMenu: (e: React.MouseEvent) => void;
  onMenuClick: (e: React.MouseEvent) => void;
  onFileDropped: (fileId: string) => void;
}) {
  const [isDragOver, setIsDragOver] = useState(false);

  return (
    <tr
      onDoubleClick={onOpen}
      onContextMenu={onContextMenu}
      onDragEnter={(e) => {
        if (e.dataTransfer.types.includes("application/x-rootbox-file")) {
          e.preventDefault();
          setIsDragOver(true);
        }
      }}
      onDragOver={(e) => {
        if (e.dataTransfer.types.includes("application/x-rootbox-file")) {
          e.preventDefault();
          e.dataTransfer.dropEffect = "move";
        }
      }}
      onDragLeave={() => setIsDragOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setIsDragOver(false);
        const fileId = e.dataTransfer.getData("application/x-rootbox-file");
        if (fileId) onFileDropped(fileId);
      }}
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === "Enter") onOpen();
      }}
      className={cn(
        "cursor-pointer transition",
        isDragOver
          ? "bg-blue-50 dark:bg-blue-900/20"
          : "hover:bg-slate-50 dark:hover:bg-slate-700/50"
      )}
    >
      <td className="px-4 py-2.5"></td>
      <td className="px-4 py-2.5">
        <div className="flex items-center gap-3">
          <FolderTypeIcon size={20} />
          <span className="font-medium text-slate-900 dark:text-white">
            {folder.name}
          </span>
        </div>
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 sm:table-cell">
        {(folder.files_count || 0) + (folder.subfolders_count || 0)} items
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 md:table-cell">
        {formatRelativeTime(folder.updated_at)}
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 lg:table-cell">Folder</td>
      <td className="px-4 py-2.5 text-right">
        <button
          onClick={onMenuClick}
          className="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-700"
          aria-label="Folder menu"
        >
          <MoreVerticalIcon className="h-4 w-4" />
        </button>
      </td>
    </tr>
  );
}

function FileRow({
  file,
  selected,
  onPreview,
  onContextMenu,
  onMenuClick,
  onToggleSelect,
}: {
  file: FileItem;
  selected: boolean;
  onPreview: () => void;
  onContextMenu: (e: React.MouseEvent) => void;
  onMenuClick: (e: React.MouseEvent) => void;
  onToggleSelect: (e: React.MouseEvent) => void;
}) {
  return (
    <tr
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
        "cursor-pointer transition active:cursor-grabbing",
        selected
          ? "bg-blue-50 dark:bg-blue-900/20"
          : "hover:bg-slate-50 dark:hover:bg-slate-700/50"
      )}
    >
      <td className="px-4 py-2.5">
        <input
          type="checkbox"
          checked={selected}
          onClick={(e) => e.stopPropagation()}
          onChange={(e) => onToggleSelect(e as unknown as React.MouseEvent)}
          className="h-4 w-4 cursor-pointer rounded border-slate-300 text-blue-600 focus:ring-blue-500"
          aria-label={selected ? "Deselect" : "Select"}
        />
      </td>
      <td className="px-4 py-2.5">
        <div className="flex items-center gap-3">
          {file.has_thumbnail ? (
            <div className="h-8 w-8 flex-shrink-0 overflow-hidden rounded bg-slate-100 dark:bg-slate-700">
              <AuthImage
                url={`/files/${file.id}/thumbnail`}
                alt={file.filename}
                className="h-full w-full object-cover"
                fallback={<FileTypeIcon mime={file.mime_type} size={20} />}
              />
            </div>
          ) : (
            <FileTypeIcon mime={file.mime_type} size={20} />
          )}
          <span className="font-medium text-slate-900 dark:text-white">
            {file.filename}
          </span>
        </div>
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 sm:table-cell">
        {formatBytes(file.size)}
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 md:table-cell">
        {formatRelativeTime(file.created_at)}
      </td>
      <td className="hidden px-4 py-2.5 text-slate-500 lg:table-cell">
        {prettifyMime(file.mime_type)}
      </td>
      <td className="px-4 py-2.5 text-right">
        <button
          onClick={onMenuClick}
          className="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-700"
          aria-label="File menu"
        >
          <MoreVerticalIcon className="h-4 w-4" />
        </button>
      </td>
    </tr>
  );
}

function prettifyMime(mime: string): string {
  const map: Record<string, string> = {
    "application/pdf": "PDF",
    "application/zip": "ZIP",
  };
  if (map[mime]) return map[mime];
  if (mime.startsWith("image/")) return "Image";
  if (mime.startsWith("video/")) return "Video";
  if (mime.startsWith("audio/")) return "Audio";
  if (mime.startsWith("text/")) return "Text";
  return mime.split(";")[0].split("/")[1]?.toUpperCase() || mime;
}
