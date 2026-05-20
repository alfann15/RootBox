"use client";

import { Suspense, useCallback, useEffect, useMemo, useState } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import { toast } from "sonner";
import {
  FolderPlusIcon,
  Loader2Icon,
  FileIcon,
  Edit3Icon,
  Trash2Icon,
  DownloadIcon,
  Share2Icon,
  CopyIcon,
  UploadIcon,
  EyeIcon,
} from "lucide-react";
import { Breadcrumb } from "@/components/files/breadcrumb";
import { FileGrid } from "@/components/files/file-grid";
import { FileList } from "@/components/files/file-list";
import { UploadModal } from "@/components/files/upload-modal";
import { FilePreview } from "@/components/files/file-preview";
import { ShareDialog } from "@/components/files/share-dialog";
import { BulkActionBar } from "@/components/files/bulk-action-bar";
import {
  FileGridSkeleton,
  FileListSkeleton,
} from "@/components/ui/skeleton";
import {
  FilesToolbar,
  type ViewMode,
  type GridSize,
  type SortKey,
  type SortOrder,
  type FilterType,
} from "@/components/files/toolbar";
import { ContextMenu, type ContextMenuItem } from "@/components/ui/context-menu";
import { PromptDialog, ConfirmDialog } from "@/components/ui/dialogs";
import { folderApi, fileApi } from "@/lib/api/files";
import { extractErrorMessage } from "@/lib/api/client";
import { usePageTitle } from "@/hooks/use-page-title";
import { useKeyboardShortcut } from "@/hooks/use-keyboard-shortcut";
import type { FolderItem, FileItem, FolderContents } from "@/types/api";

const VIEW_KEY = "rb-files-view";
const GRID_SIZE_KEY = "rb-files-grid-size";
const SORT_KEY_KEY = "rb-files-sort-key";
const SORT_ORDER_KEY = "rb-files-sort-order";

export default function FilesPage() {
  return (
    <Suspense fallback={<LoadingSpinner />}>
      <FilesPageContent />
    </Suspense>
  );
}

function LoadingSpinner() {
  return (
    <div className="flex h-64 items-center justify-center">
      <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
    </div>
  );
}

function FilesPageContent() {
  const router = useRouter();
  const params = useSearchParams();
  const folderId = params.get("folder");

  usePageTitle("Files");

  // View preferences (persisted di localStorage)
  const [view, setView] = useState<ViewMode>("grid");
  const [gridSize, setGridSize] = useState<GridSize>("medium");
  const [sortKey, setSortKey] = useState<SortKey>("name");
  const [sortOrder, setSortOrder] = useState<SortOrder>("asc");
  const [filterType, setFilterType] = useState<FilterType>("");

  // Hydrate dari localStorage di client
  useEffect(() => {
    const savedView = localStorage.getItem(VIEW_KEY) as ViewMode | null;
    const savedGridSize = localStorage.getItem(GRID_SIZE_KEY) as GridSize | null;
    const savedSortKey = localStorage.getItem(SORT_KEY_KEY) as SortKey | null;
    const savedSortOrder = localStorage.getItem(SORT_ORDER_KEY) as SortOrder | null;
    if (savedView) setView(savedView);
    if (savedGridSize) setGridSize(savedGridSize);
    if (savedSortKey) setSortKey(savedSortKey);
    if (savedSortOrder) setSortOrder(savedSortOrder);
  }, []);

  function handleViewChange(v: ViewMode) {
    setView(v);
    localStorage.setItem(VIEW_KEY, v);
  }
  function handleGridSizeChange(s: GridSize) {
    setGridSize(s);
    localStorage.setItem(GRID_SIZE_KEY, s);
  }
  function handleSortChange(k: SortKey, o: SortOrder) {
    setSortKey(k);
    setSortOrder(o);
    localStorage.setItem(SORT_KEY_KEY, k);
    localStorage.setItem(SORT_ORDER_KEY, o);
  }

  const [contents, setContents] = useState<FolderContents | null>(null);
  const [loading, setLoading] = useState(true);

  const [uploadOpen, setUploadOpen] = useState(false);
  const [newFolderOpen, setNewFolderOpen] = useState(false);
  const [previewFile, setPreviewFile] = useState<FileItem | null>(null);
  const [shareTarget, setShareTarget] = useState<
    | { type: "file"; id: string; name: string }
    | { type: "folder"; id: string; name: string }
    | null
  >(null);
  const [renameTarget, setRenameTarget] = useState<{
    type: "file" | "folder";
    id: string;
    name: string;
  } | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<{
    type: "file" | "folder";
    id: string;
    name: string;
  } | null>(null);
  const [contextMenu, setContextMenu] = useState<{
    x: number;
    y: number;
    items: ContextMenuItem[];
  } | null>(null);

  // Selection state
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [bulkMoveOpen, setBulkMoveOpen] = useState(false);
  const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false);

  function toggleSelect(fileId: string, e?: React.MouseEvent) {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(fileId)) next.delete(fileId);
      else next.add(fileId);
      return next;
    });
  }

  function toggleSelectAll() {
    if (selectedIds.size === filteredFiles.length) {
      setSelectedIds(new Set());
    } else {
      setSelectedIds(new Set(filteredFiles.map((f) => f.id)));
    }
  }

  function clearSelection() {
    setSelectedIds(new Set());
  }

  // Keyboard shortcuts
  useKeyboardShortcut({ key: "u", ctrlOrMeta: true }, () =>
    setUploadOpen(true)
  );
  useKeyboardShortcut({ key: "n", ctrlOrMeta: true, shift: true }, () =>
    setNewFolderOpen(true)
  );
  useKeyboardShortcut({ key: "Escape", skipInputs: false }, () => {
    setContextMenu(null);
    setPreviewFile(null);
    clearSelection();
  });
  useKeyboardShortcut({ key: "a", ctrlOrMeta: true }, () => {
    toggleSelectAll();
  });

  const loadContents = useCallback(async () => {
    setLoading(true);
    try {
      const data = await folderApi.getContents(folderId);
      setContents(data);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [folderId]);

  useEffect(() => {
    loadContents();
  }, [loadContents]);

  // ============================================================================
  // Sort & filter (client-side)
  // ============================================================================

  const sortedFolders = useMemo(() => {
    if (!contents) return [];
    const list = [...contents.subfolders];
    list.sort((a, b) => {
      let cmp = 0;
      switch (sortKey) {
        case "name":
          cmp = a.name.localeCompare(b.name);
          break;
        case "size":
          cmp = (a.files_count || 0) - (b.files_count || 0);
          break;
        case "created_at":
          cmp =
            new Date(a.created_at).getTime() - new Date(b.created_at).getTime();
          break;
        case "updated_at":
          cmp =
            new Date(a.updated_at).getTime() - new Date(b.updated_at).getTime();
          break;
      }
      return sortOrder === "asc" ? cmp : -cmp;
    });
    return list;
  }, [contents, sortKey, sortOrder]);

  const filteredFiles = useMemo(() => {
    if (!contents) return [];
    let list = contents.files;
    if (filterType) {
      list = list.filter((f) => matchesFilter(f.mime_type, filterType));
    }
    list = [...list].sort((a, b) => {
      let cmp = 0;
      switch (sortKey) {
        case "name":
          cmp = a.filename.localeCompare(b.filename);
          break;
        case "size":
          cmp = a.size - b.size;
          break;
        case "created_at":
          cmp =
            new Date(a.created_at).getTime() - new Date(b.created_at).getTime();
          break;
        case "updated_at":
          cmp =
            new Date(a.updated_at).getTime() - new Date(b.updated_at).getTime();
          break;
      }
      return sortOrder === "asc" ? cmp : -cmp;
    });
    return list;
  }, [contents, sortKey, sortOrder, filterType]);

  // Hide folders saat ada filter type aktif
  const displayedFolders = filterType ? [] : sortedFolders;

  // ============================================================================
  // Menu builders
  // ============================================================================

  const buildFileMenuItems = (file: FileItem): ContextMenuItem[] => [
    {
      label: "Preview",
      icon: <EyeIcon className="h-4 w-4" />,
      onClick: () => setPreviewFile(file),
    },
    {
      label: "Download",
      icon: <DownloadIcon className="h-4 w-4" />,
      onClick: () =>
        fileApi
          .download(file.id, file.filename)
          .catch((err) => toast.error(extractErrorMessage(err))),
    },
    { separator: true, label: "", onClick: () => {} },
    {
      label: "Rename",
      icon: <Edit3Icon className="h-4 w-4" />,
      onClick: () =>
        setRenameTarget({ type: "file", id: file.id, name: file.filename }),
    },
    {
      label: "Share",
      icon: <Share2Icon className="h-4 w-4" />,
      onClick: () =>
        setShareTarget({ type: "file", id: file.id, name: file.filename }),
    },
    {
      label: "Make a copy",
      icon: <CopyIcon className="h-4 w-4" />,
      onClick: async () => {
        try {
          await fileApi.copy(file.id, folderId);
          toast.success("File copied");
          loadContents();
        } catch (e) {
          toast.error(extractErrorMessage(e));
        }
      },
    },
    { separator: true, label: "", onClick: () => {} },
    {
      label: "Move to Trash",
      icon: <Trash2Icon className="h-4 w-4" />,
      onClick: () =>
        setDeleteTarget({ type: "file", id: file.id, name: file.filename }),
      danger: true,
    },
  ];

  const buildFolderMenuItems = (folder: FolderItem): ContextMenuItem[] => [
    {
      label: "Open",
      icon: <FileIcon className="h-4 w-4" />,
      onClick: () => router.push(`/files?folder=${folder.id}`),
    },
    {
      label: "Rename",
      icon: <Edit3Icon className="h-4 w-4" />,
      onClick: () =>
        setRenameTarget({ type: "folder", id: folder.id, name: folder.name }),
    },
    {
      label: "Share",
      icon: <Share2Icon className="h-4 w-4" />,
      onClick: () =>
        setShareTarget({ type: "folder", id: folder.id, name: folder.name }),
    },
    { separator: true, label: "", onClick: () => {} },
    {
      label: "Move to Trash",
      icon: <Trash2Icon className="h-4 w-4" />,
      onClick: () =>
        setDeleteTarget({ type: "folder", id: folder.id, name: folder.name }),
      danger: true,
    },
  ];

  const fileCtx = (e: React.MouseEvent, file: FileItem) => {
    e.preventDefault();
    setContextMenu({ x: e.clientX, y: e.clientY, items: buildFileMenuItems(file) });
  };
  const folderCtx = (e: React.MouseEvent, folder: FolderItem) => {
    e.preventDefault();
    setContextMenu({ x: e.clientX, y: e.clientY, items: buildFolderMenuItems(folder) });
  };
  const fileMenuClick = (e: React.MouseEvent, file: FileItem) => {
    e.preventDefault();
    e.stopPropagation();
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    setContextMenu({
      x: rect.left,
      y: rect.bottom + 4,
      items: buildFileMenuItems(file),
    });
  };
  const folderMenuClick = (e: React.MouseEvent, folder: FolderItem) => {
    e.preventDefault();
    e.stopPropagation();
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    setContextMenu({
      x: rect.left,
      y: rect.bottom + 4,
      items: buildFolderMenuItems(folder),
    });
  };

  if (loading && !contents) {
    return (
      <div>
        <div className="mb-6 h-8 w-48 animate-pulse rounded bg-slate-200 dark:bg-slate-700" />
        {view === "grid" ? <FileGridSkeleton /> : <FileListSkeleton />}
      </div>
    );
  }

  // Move file via drag-drop
  const handleMoveFileToFolder = async (
    fileId: string,
    targetFolderId: string | null
  ) => {
    // Skip kalau drop ke folder yang sama dengan parent saat ini
    if (targetFolderId === folderId) return;
    try {
      await fileApi.move(fileId, targetFolderId);
      toast.success("File moved");
      loadContents();
    } catch (e) {
      toast.error(extractErrorMessage(e));
    }
  };

  // Move folder via drag-drop
  const handleMoveFolderToFolder = async (
    sourceFolderId: string,
    targetFolderId: string
  ) => {
    if (sourceFolderId === targetFolderId) return;
    try {
      await folderApi.move(sourceFolderId, targetFolderId);
      toast.success("Folder moved");
      loadContents();
    } catch (e) {
      toast.error(extractErrorMessage(e));
    }
  };

  const isEmpty =
    contents &&
    displayedFolders.length === 0 &&
    filteredFiles.length === 0;

  return (
    <div>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 dark:text-white">
            My Files
          </h1>
          <div className="mt-1">
            <Breadcrumb
              items={contents?.breadcrumb || [{ id: null, name: "Home" }]}
              onFileDroppedToFolder={handleMoveFileToFolder}
              onFolderDroppedToFolder={(folderId, targetFolderId) =>
                handleMoveFolderToFolder(folderId, targetFolderId || "")
              }
            />
          </div>
        </div>
        <div className="flex gap-2">
          <button
            onClick={() => setNewFolderOpen(true)}
            className="flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
          >
            <FolderPlusIcon className="h-4 w-4" />
            New Folder
          </button>
          <button
            onClick={() => setUploadOpen(true)}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700"
          >
            <UploadIcon className="h-4 w-4" />
            Upload
          </button>
        </div>
      </div>

      {/* Toolbar */}
      <div className="mb-4 flex justify-end">
        <FilesToolbar
          view={view}
          onViewChange={handleViewChange}
          gridSize={gridSize}
          onGridSizeChange={handleGridSizeChange}
          sortKey={sortKey}
          sortOrder={sortOrder}
          onSortChange={handleSortChange}
          filterType={filterType}
          onFilterChange={setFilterType}
        />
      </div>

      {isEmpty ? (
        <button
          onClick={() => setUploadOpen(true)}
          className="group flex w-full flex-col items-center justify-center rounded-xl border-2 border-dashed border-slate-300 bg-white p-12 text-center transition hover:border-blue-400 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:hover:bg-slate-800/70"
        >
          <UploadIcon className="h-12 w-12 text-slate-400 group-hover:text-blue-500" />
          <p className="mt-3 font-medium text-slate-700 dark:text-slate-200">
            {filterType ? `No ${filterType} files in this folder` : "This folder is empty"}
          </p>
          <p className="text-sm text-slate-500">
            {filterType ? "Try a different filter" : "Click here to upload your first file"}
          </p>
        </button>
      ) : view === "grid" ? (
        <FileGrid
          folders={displayedFolders}
          files={filteredFiles}
          gridSize={gridSize}
          selectedIds={selectedIds}
          onFilePreview={(f) => setPreviewFile(f)}
          onFolderContextMenu={folderCtx}
          onFileContextMenu={fileCtx}
          onFolderMenuClick={folderMenuClick}
          onFileMenuClick={fileMenuClick}
          onMoveFileToFolder={handleMoveFileToFolder}
          onMoveFolderToFolder={handleMoveFolderToFolder}
          onToggleSelect={toggleSelect}
        />
      ) : (
        <FileList
          folders={displayedFolders}
          files={filteredFiles}
          selectedIds={selectedIds}
          onFilePreview={(f) => setPreviewFile(f)}
          onFolderContextMenu={folderCtx}
          onFileContextMenu={fileCtx}
          onFolderMenuClick={folderMenuClick}
          onFileMenuClick={fileMenuClick}
          onMoveFileToFolder={handleMoveFileToFolder}
          onToggleSelect={toggleSelect}
          onToggleSelectAll={toggleSelectAll}
        />
      )}

      {/* Context menu */}
      {contextMenu && (
        <ContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          items={contextMenu.items}
          onClose={() => setContextMenu(null)}
        />
      )}

      {/* Bulk action bar */}
      <BulkActionBar
        selectedCount={selectedIds.size}
        onClear={clearSelection}
        onDelete={() => setBulkDeleteOpen(true)}
        onMove={() => toast.info("Bulk move dialog coming soon")}
      />

      {/* Bulk delete confirm */}
      <ConfirmDialog
        open={bulkDeleteOpen}
        onClose={() => setBulkDeleteOpen(false)}
        title={`Delete ${selectedIds.size} file(s)?`}
        message={`Selected files will be moved to Trash. You can restore them within 30 days.`}
        confirmText="Move to Trash"
        danger
        onConfirm={async () => {
          try {
            await fileApi.bulkDelete(Array.from(selectedIds));
            toast.success(`${selectedIds.size} file(s) moved to trash`);
            clearSelection();
            loadContents();
          } catch (e) {
            toast.error(extractErrorMessage(e));
          }
        }}
      />

      <UploadModal
        open={uploadOpen}
        onClose={() => setUploadOpen(false)}
        folderId={folderId}
        onUploaded={loadContents}
      />

      <FilePreview
        file={previewFile}
        files={filteredFiles}
        onNavigate={setPreviewFile}
        onClose={() => setPreviewFile(null)}
      />

      <ShareDialog
        open={!!shareTarget}
        onClose={() => setShareTarget(null)}
        target={shareTarget}
      />

      <PromptDialog
        open={newFolderOpen}
        onClose={() => setNewFolderOpen(false)}
        title="Create New Folder"
        label="Folder name"
        placeholder="My Folder"
        confirmText="Create"
        onConfirm={async (name) => {
          try {
            await folderApi.create(name, folderId);
            toast.success("Folder created");
            loadContents();
          } catch (e) {
            toast.error(extractErrorMessage(e));
          }
        }}
      />

      {renameTarget && (
        <PromptDialog
          open={!!renameTarget}
          onClose={() => setRenameTarget(null)}
          title={`Rename ${renameTarget.type}`}
          label="New name"
          defaultValue={renameTarget.name}
          confirmText="Rename"
          onConfirm={async (name) => {
            try {
              if (renameTarget.type === "file") {
                await fileApi.rename(renameTarget.id, name);
              } else {
                await folderApi.rename(renameTarget.id, name);
              }
              toast.success("Renamed");
              loadContents();
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}

      {deleteTarget && (
        <ConfirmDialog
          open={!!deleteTarget}
          onClose={() => setDeleteTarget(null)}
          title={`Delete ${deleteTarget.type}?`}
          message={`"${deleteTarget.name}" will be moved to Trash. You can restore it within 30 days.`}
          confirmText="Move to Trash"
          danger
          onConfirm={async () => {
            try {
              if (deleteTarget.type === "file") {
                await fileApi.delete(deleteTarget.id);
              } else {
                await folderApi.delete(deleteTarget.id);
              }
              toast.success("Moved to Trash");
              loadContents();
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}
    </div>
  );
}

function matchesFilter(mime: string, filter: FilterType): boolean {
  const m = mime.toLowerCase();
  switch (filter) {
    case "image":
      return m.startsWith("image/");
    case "video":
      return m.startsWith("video/");
    case "audio":
      return m.startsWith("audio/");
    case "text":
      return m.startsWith("text/");
    case "document":
      return (
        m === "application/pdf" ||
        m.includes("word") ||
        m.includes("document") ||
        m.includes("sheet") ||
        m.includes("excel") ||
        m.includes("presentation") ||
        m.includes("powerpoint")
      );
    case "archive":
      return (
        m.includes("zip") ||
        m.includes("rar") ||
        m.includes("tar") ||
        m.includes("gzip") ||
        m.includes("7z")
      );
    default:
      return true;
  }
}
