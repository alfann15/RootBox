"use client";

import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import { Loader2Icon, FilterIcon, XIcon } from "lucide-react";
import { adminApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { formatRelativeTime, formatDate, cn } from "@/lib/utils";
import type { ActivityLog, PaginationMeta } from "@/types/api";

const actionFilters = [
  { value: "", label: "All actions" },
  { value: "user.login", label: "Logins" },
  { value: "user.login_failed", label: "Failed logins" },
  { value: "user.register", label: "Registrations" },
  { value: "user.password_changed", label: "Password changes" },
  { value: "user.password_reset_completed", label: "Password resets" },
  { value: "file.upload", label: "File uploads" },
  { value: "file.download", label: "File downloads" },
  { value: "file.delete", label: "File deletes" },
];

const actionLabels: Record<string, { label: string; cls: string }> = {
  "user.register": { label: "Account created", cls: "text-green-600" },
  "user.login": { label: "Logged in", cls: "text-slate-600" },
  "user.login_failed": { label: "Failed login", cls: "text-red-600" },
  "user.logout": { label: "Logged out", cls: "text-slate-600" },
  "user.password_changed": { label: "Password changed", cls: "text-amber-600" },
  "user.password_reset_requested": { label: "Reset requested", cls: "text-amber-600" },
  "user.password_reset_completed": { label: "Password reset", cls: "text-amber-600" },
  "user.email_verified": { label: "Email verified", cls: "text-green-600" },
  "user.profile_updated": { label: "Profile updated", cls: "text-slate-600" },
  "user.avatar_updated": { label: "Avatar updated", cls: "text-slate-600" },
  "file.upload": { label: "File uploaded", cls: "text-blue-600" },
  "file.download": { label: "File downloaded", cls: "text-purple-600" },
  "file.delete": { label: "File deleted", cls: "text-red-600" },
};

export default function AdminActivityPage() {
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [meta, setMeta] = useState<PaginationMeta | null>(null);
  const [loading, setLoading] = useState(true);
  const [actionFilter, setActionFilter] = useState("");
  const [page, setPage] = useState(1);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const resp = await adminApi.getActivityLog({
        action: actionFilter || undefined,
        page,
        per_page: 50,
      });
      setLogs(resp.data || []);
      setMeta(resp.meta || null);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [actionFilter, page]);

  useEffect(() => {
    load();
  }, [load]);

  const totalPages = meta?.total_pages || 1;

  return (
    <div>
      {/* Toolbar */}
      <div className="mb-4 flex flex-wrap items-center gap-2">
        <div className="flex items-center gap-2">
          <FilterIcon className="h-4 w-4 text-slate-500" />
          <select
            value={actionFilter}
            onChange={(e) => {
              setActionFilter(e.target.value);
              setPage(1);
            }}
            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-800 dark:text-white"
          >
            {actionFilters.map((f) => (
              <option key={f.value} value={f.value}>
                {f.label}
              </option>
            ))}
          </select>
          {actionFilter && (
            <button
              onClick={() => {
                setActionFilter("");
                setPage(1);
              }}
              className="rounded p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-700"
              aria-label="Clear filter"
            >
              <XIcon className="h-4 w-4" />
            </button>
          )}
        </div>
        {meta && (
          <p className="ml-auto text-xs text-slate-500">
            {meta.total.toLocaleString()} total events
          </p>
        )}
      </div>

      {/* Logs table */}
      {loading ? (
        <div className="flex h-64 items-center justify-center">
          <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
        </div>
      ) : logs.length === 0 ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <p className="text-slate-500">No activity matches your filter</p>
        </div>
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wider text-slate-500 dark:border-slate-700 dark:bg-slate-900/50 dark:text-slate-400">
              <tr>
                <th className="px-4 py-3">Action</th>
                <th className="hidden px-4 py-3 sm:table-cell">User</th>
                <th className="hidden px-4 py-3 md:table-cell">IP</th>
                <th className="hidden px-4 py-3 lg:table-cell">When</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200 dark:divide-slate-700">
              {logs.map((log) => {
                const cfg = actionLabels[log.action] || {
                  label: log.action,
                  cls: "text-slate-600",
                };
                return (
                  <tr key={log.id} className="hover:bg-slate-50 dark:hover:bg-slate-700/50">
                    <td className="px-4 py-2.5">
                      <span className={cn("text-sm font-medium", cfg.cls)}>
                        {cfg.label}
                      </span>
                    </td>
                    <td className="hidden px-4 py-2.5 text-sm sm:table-cell">
                      {log.user ? (
                        <span className="text-slate-700 dark:text-slate-200">
                          @{log.user.username}
                        </span>
                      ) : (
                        <span className="text-slate-400">System</span>
                      )}
                    </td>
                    <td className="hidden px-4 py-2.5 text-xs text-slate-500 md:table-cell">
                      {log.ip_address || "-"}
                    </td>
                    <td
                      className="hidden px-4 py-2.5 text-xs text-slate-500 lg:table-cell"
                      title={formatDate(log.created_at)}
                    >
                      {formatRelativeTime(log.created_at)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="mt-4 flex items-center justify-center gap-2">
          <button
            onClick={() => setPage(Math.max(1, page - 1))}
            disabled={page === 1}
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200"
          >
            Previous
          </button>
          <span className="text-sm text-slate-600 dark:text-slate-300">
            Page {page} of {totalPages}
          </span>
          <button
            onClick={() => setPage(Math.min(totalPages, page + 1))}
            disabled={page >= totalPages}
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200"
          >
            Next
          </button>
        </div>
      )}
    </div>
  );
}
