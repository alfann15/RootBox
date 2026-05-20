"use client";

import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  Trash2Icon,
  RotateCcwIcon,
  XCircleIcon,
  AlertTriangleIcon,
  FolderIcon,
} from "lucide-react";
import { ConfirmDialog } from "@/components/ui/dialogs";
import { FileTypeIcon } from "@/components/files/file-icon";
import { trashApi } from "@/lib/api/files";
import { extractErrorMessage } from "@/lib/api/client";
import { usePageTitle } from "@/hooks/use-page-title";
import { formatBytes, formatRelativeTime, formatDate } from "@/lib/utils";
import type { TrashItem } from "@/types/api";

export default function TrashPage() {
  usePageTitle("Trash");
  const [items, setItems] = useState<TrashItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [emptyOpen, setEmptyOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<TrashItem | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const resp = await trashApi.list(1, 100);
      setItems(resp.data || []);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function handleRestore(item: TrashItem) {
    try {
      await trashApi.restore(item.id);
      toast.success(`"${item.filename}" restored`);
      load();
    } catch (e) {
      toast.error(extractErrorMessage(e));
    }
  }

  return (
    <div>
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Trash</h1>
          <p className="mt-1 text-sm text-slate-500">
            Items in trash are automatically deleted after 30 days.
          </p>
        </div>
        {items.length > 0 && (
          <button
            onClick={() => setEmptyOpen(true)}
            className="flex items-center gap-2 rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-100 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-400 dark:hover:bg-red-900/40"
          >
            <XCircleIcon className="h-4 w-4" />
            Empty trash
          </button>
        )}
      </div>

      {/* Warning banner */}
      {items.length > 0 && (
        <div className="mb-4 flex items-start gap-3 rounded-lg border border-amber-200 bg-amber-50 p-3 dark:border-amber-800/50 dark:bg-amber-900/20">
          <AlertTriangleIcon className="mt-0.5 h-4 w-4 flex-shrink-0 text-amber-600 dark:text-amber-400" />
          <p className="text-xs text-amber-800 dark:text-amber-300">
            Files moved to trash are kept for 30 days before permanent deletion. Storage quota
            still counts these files until they are permanently deleted.
          </p>
        </div>
      )}

      {loading ? (
        <div className="flex h-64 items-center justify-center">
          <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <Trash2Icon className="mx-auto h-12 w-12 text-slate-300" />
          <p className="mt-3 text-slate-500">Trash is empty</p>
          <p className="text-xs text-slate-400">
            Deleted files will appear here for 30 days
          </p>
        </div>
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wider text-slate-500 dark:border-slate-700 dark:bg-slate-900/50 dark:text-slate-400">
              <tr>
                <th className="px-4 py-3">Name</th>
                <th className="hidden px-4 py-3 sm:table-cell">Size</th>
                <th className="hidden px-4 py-3 md:table-cell">Deleted</th>
                <th className="hidden px-4 py-3 lg:table-cell">Auto-delete</th>
                <th className="px-4 py-3 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200 dark:divide-slate-700">
              {items.map((item) => (
                <tr
                  key={item.id}
                  className="transition hover:bg-slate-50 dark:hover:bg-slate-700/50"
                >
                  <td className="px-4 py-2.5">
                    <div className="flex items-center gap-3">
                      {item.type === "folder" ? (
                        <FolderIcon className="h-5 w-5 text-amber-500" />
                      ) : (
                        <FileTypeIcon mime={item.mime_type} size={20} />
                      )}
                      <span className="font-medium text-slate-900 dark:text-white">
                        {item.filename}
                      </span>
                    </div>
                  </td>
                  <td className="hidden px-4 py-2.5 text-slate-500 sm:table-cell">
                    {formatBytes(item.size)}
                  </td>
                  <td
                    className="hidden px-4 py-2.5 text-slate-500 md:table-cell"
                    title={formatDate(item.deleted_at)}
                  >
                    {formatRelativeTime(item.deleted_at)}
                  </td>
                  <td
                    className="hidden px-4 py-2.5 text-slate-500 lg:table-cell"
                    title={formatDate(item.auto_delete_at)}
                  >
                    {formatRelativeTime(item.auto_delete_at)}
                  </td>
                  <td className="px-4 py-2.5 text-right">
                    <div className="flex justify-end gap-1">
                      <button
                        onClick={() => handleRestore(item)}
                        className="flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-blue-600 hover:bg-blue-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
                        title="Restore"
                      >
                        <RotateCcwIcon className="h-3.5 w-3.5" />
                        Restore
                      </button>
                      <button
                        onClick={() => setDeleteTarget(item)}
                        className="flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/30"
                        title="Delete permanently"
                      >
                        <Trash2Icon className="h-3.5 w-3.5" />
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Confirm permanent delete */}
      {deleteTarget && (
        <ConfirmDialog
          open={!!deleteTarget}
          onClose={() => setDeleteTarget(null)}
          title="Delete permanently?"
          message={`"${deleteTarget.filename}" will be deleted forever and cannot be recovered. Storage quota will be freed.`}
          confirmText="Delete forever"
          danger
          onConfirm={async () => {
            try {
              await trashApi.permanentDelete(deleteTarget.id);
              toast.success("File deleted permanently");
              load();
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}

      {/* Confirm empty trash */}
      <ConfirmDialog
        open={emptyOpen}
        onClose={() => setEmptyOpen(false)}
        title="Empty trash?"
        message={`All ${items.length} item(s) will be permanently deleted and cannot be recovered. This action will free up storage space.`}
        confirmText="Empty trash"
        danger
        onConfirm={async () => {
          try {
            await trashApi.empty();
            toast.success("Trash emptied");
            load();
          } catch (e) {
            toast.error(extractErrorMessage(e));
          }
        }}
      />
    </div>
  );
}
