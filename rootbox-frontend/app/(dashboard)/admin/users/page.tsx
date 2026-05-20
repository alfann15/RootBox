"use client";

import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  SearchIcon,
  UserPlusIcon,
  MoreVerticalIcon,
  PauseCircleIcon,
  PlayCircleIcon,
  KeyIcon,
  Trash2Icon,
  HardDriveIcon,
  ShieldIcon,
} from "lucide-react";
import { adminApi, type AdminUserInput } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { useAuthStore } from "@/store/auth";
import { Modal } from "@/components/ui/modal";
import { ConfirmDialog, PromptDialog } from "@/components/ui/dialogs";
import { ContextMenu, type ContextMenuItem } from "@/components/ui/context-menu";
import { UserAvatar } from "@/components/ui/user-avatar";
import { formatBytes, formatRelativeTime, cn } from "@/lib/utils";
import type { User, PaginationMeta } from "@/types/api";

export default function AdminUsersPage() {
  const me = useAuthStore((s) => s.user);
  const [users, setUsers] = useState<User[]>([]);
  const [meta, setMeta] = useState<PaginationMeta | null>(null);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState<string>("");

  const [createOpen, setCreateOpen] = useState(false);
  const [contextMenu, setContextMenu] = useState<{
    x: number;
    y: number;
    items: ContextMenuItem[];
  } | null>(null);
  const [quotaTarget, setQuotaTarget] = useState<User | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<User | null>(null);
  const [resetTarget, setResetTarget] = useState<User | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const resp = await adminApi.listUsers({
        status: statusFilter || undefined,
        search: search || undefined,
        per_page: 50,
      });
      setUsers(resp.data || []);
      setMeta(resp.meta || null);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [statusFilter, search]);

  useEffect(() => {
    const t = setTimeout(load, 300); // debounce
    return () => clearTimeout(t);
  }, [load]);

  function buildMenuItems(user: User): ContextMenuItem[] {
    const isSelf = user.id === me?.id;
    const items: ContextMenuItem[] = [];

    if (user.status === "suspended") {
      items.push({
        label: "Activate",
        icon: <PlayCircleIcon className="h-4 w-4" />,
        onClick: async () => {
          try {
            await adminApi.activateUser(user.id);
            toast.success("User activated");
            load();
          } catch (e) {
            toast.error(extractErrorMessage(e));
          }
        },
      });
    } else if (!isSelf && user.role !== "admin") {
      items.push({
        label: "Suspend",
        icon: <PauseCircleIcon className="h-4 w-4" />,
        onClick: async () => {
          try {
            await adminApi.suspendUser(user.id);
            toast.success("User suspended");
            load();
          } catch (e) {
            toast.error(extractErrorMessage(e));
          }
        },
      });
    }

    items.push({
      label: "Update quota",
      icon: <HardDriveIcon className="h-4 w-4" />,
      onClick: () => setQuotaTarget(user),
    });

    items.push({
      label: "Reset password",
      icon: <KeyIcon className="h-4 w-4" />,
      onClick: () => setResetTarget(user),
    });

    if (!isSelf && user.role !== "admin") {
      items.push({ separator: true, label: "", onClick: () => {} });
      items.push({
        label: "Delete user",
        icon: <Trash2Icon className="h-4 w-4" />,
        onClick: () => setDeleteTarget(user),
        danger: true,
      });
    }

    return items;
  }

  function handleMenuClick(e: React.MouseEvent, user: User) {
    e.preventDefault();
    e.stopPropagation();
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    setContextMenu({
      x: rect.left,
      y: rect.bottom + 4,
      items: buildMenuItems(user),
    });
  }

  return (
    <div>
      {/* Toolbar */}
      <div className="mb-4 flex flex-wrap items-center gap-2">
        <div className="relative min-w-[200px] flex-1">
          <SearchIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <input
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search by username, email, or name..."
            className="block w-full rounded-lg border border-slate-300 bg-white py-2 pl-10 pr-3 text-sm focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-800 dark:text-white"
          />
        </div>
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-800 dark:text-white"
        >
          <option value="">All statuses</option>
          <option value="active">Active</option>
          <option value="unverified">Unverified</option>
          <option value="suspended">Suspended</option>
        </select>
        <button
          onClick={() => setCreateOpen(true)}
          className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
        >
          <UserPlusIcon className="h-4 w-4" />
          Create User
        </button>
      </div>

      {/* Users table */}
      {loading ? (
        <div className="flex h-64 items-center justify-center">
          <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
        </div>
      ) : users.length === 0 ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <p className="text-slate-500">No users found</p>
        </div>
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wider text-slate-500 dark:border-slate-700 dark:bg-slate-900/50 dark:text-slate-400">
              <tr>
                <th className="px-4 py-3">User</th>
                <th className="hidden px-4 py-3 sm:table-cell">Status</th>
                <th className="hidden px-4 py-3 md:table-cell">Storage</th>
                <th className="hidden px-4 py-3 lg:table-cell">Last login</th>
                <th className="px-4 py-3 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200 dark:divide-slate-700">
              {users.map((u) => (
                <tr
                  key={u.id}
                  className="transition hover:bg-slate-50 dark:hover:bg-slate-700/50"
                >
                  <td className="px-4 py-2.5">
                    <div className="flex items-center gap-3">
                      <UserAvatar
                        userId={u.id}
                        hasAvatar={!!u.avatar_url}
                        fullName={u.full_name}
                        size={36}
                      />
                      <div>
                        <div className="flex items-center gap-1.5">
                          <span className="font-medium text-slate-900 dark:text-white">
                            {u.full_name}
                          </span>
                          {u.role === "admin" && (
                            <ShieldIcon
                              className="h-3.5 w-3.5 text-purple-500"
                            />
                          )}
                        </div>
                        <p className="text-xs text-slate-500">
                          @{u.username} · {u.email}
                        </p>
                      </div>
                    </div>
                  </td>
                  <td className="hidden px-4 py-2.5 sm:table-cell">
                    <StatusBadge status={u.status} />
                  </td>
                  <td className="hidden px-4 py-2.5 md:table-cell">
                    <div className="text-xs">
                      <p className="text-slate-700 dark:text-slate-300">
                        {formatBytes(u.storage.used)} / {formatBytes(u.storage.quota)}
                      </p>
                      <div className="mt-1 h-1 w-24 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
                        <div
                          className={cn(
                            "h-full",
                            u.storage.percentage >= 90
                              ? "bg-red-500"
                              : u.storage.percentage >= 75
                              ? "bg-amber-500"
                              : "bg-blue-500"
                          )}
                          style={{ width: `${Math.min(100, u.storage.percentage)}%` }}
                        />
                      </div>
                    </div>
                  </td>
                  <td className="hidden px-4 py-2.5 text-xs text-slate-500 lg:table-cell">
                    {u.last_login_at
                      ? formatRelativeTime(u.last_login_at)
                      : "Never"}
                  </td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      onClick={(e) => handleMenuClick(e, u)}
                      className="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-700"
                    >
                      <MoreVerticalIcon className="h-4 w-4" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {meta && (
        <p className="mt-3 text-xs text-slate-500">
          Showing {users.length} of {meta.total} users
        </p>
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

      {/* Create user modal */}
      <CreateUserModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={load}
      />

      {/* Quota dialog */}
      {quotaTarget && (
        <QuotaDialog
          user={quotaTarget}
          onClose={() => setQuotaTarget(null)}
          onUpdated={load}
        />
      )}

      {/* Delete confirm */}
      {deleteTarget && (
        <ConfirmDialog
          open={!!deleteTarget}
          onClose={() => setDeleteTarget(null)}
          title="Delete user permanently?"
          message={`User "${deleteTarget.full_name}" and ALL their files will be deleted forever. This cannot be undone.`}
          confirmText="Delete user"
          danger
          onConfirm={async () => {
            try {
              await adminApi.deleteUser(deleteTarget.id);
              toast.success("User deleted");
              load();
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}

      {/* Reset password confirm */}
      {resetTarget && (
        <ConfirmDialog
          open={!!resetTarget}
          onClose={() => setResetTarget(null)}
          title="Send password reset email?"
          message={`A password reset link will be sent to ${resetTarget.email}.`}
          confirmText="Send reset email"
          onConfirm={async () => {
            try {
              await adminApi.resetUserPassword(resetTarget.id);
              toast.success("Reset email sent");
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}
    </div>
  );
}

// ============================================================================

function StatusBadge({ status }: { status: string }) {
  const config = {
    active: { label: "Active", cls: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-300" },
    unverified: { label: "Unverified", cls: "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300" },
    suspended: { label: "Suspended", cls: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300" },
  }[status] || { label: status, cls: "bg-slate-100 text-slate-700" };
  return (
    <span className={cn("inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium", config.cls)}>
      {config.label}
    </span>
  );
}

// ============================================================================

function CreateUserModal({
  open,
  onClose,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  onCreated: () => void;
}) {
  const [form, setForm] = useState<AdminUserInput>({
    username: "",
    email: "",
    password: "",
    full_name: "",
    role: "user",
    quota: 5368709120, // 5 GB default
  });
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (open) {
      setForm({
        username: "",
        email: "",
        password: "",
        full_name: "",
        role: "user",
        quota: 5368709120,
      });
    }
  }, [open]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      await adminApi.createUser(form);
      toast.success("User created");
      onCreated();
      onClose();
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <Modal open={open} onClose={onClose} title="Create New User" size="md">
      <form onSubmit={handleSubmit} className="space-y-3">
        <div>
          <label className="mb-1.5 block text-sm font-medium">Full Name</label>
          <input
            required
            value={form.full_name}
            onChange={(e) => setForm({ ...form, full_name: e.target.value })}
            className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label className="mb-1.5 block text-sm font-medium">Username</label>
            <input
              required
              value={form.username}
              onChange={(e) => setForm({ ...form, username: e.target.value.toLowerCase() })}
              className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
            />
          </div>
          <div>
            <label className="mb-1.5 block text-sm font-medium">Email</label>
            <input
              required
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
            />
          </div>
        </div>
        <div>
          <label className="mb-1.5 block text-sm font-medium">Password</label>
          <input
            required
            type="password"
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
            className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />
          <p className="mt-1 text-xs text-slate-500">Min 8 chars, with letters and numbers</p>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label className="mb-1.5 block text-sm font-medium">Role</label>
            <select
              value={form.role}
              onChange={(e) => setForm({ ...form, role: e.target.value as "user" | "admin" })}
              className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
            >
              <option value="user">User</option>
              <option value="admin">Admin</option>
            </select>
          </div>
          <div>
            <label className="mb-1.5 block text-sm font-medium">Quota (GB)</label>
            <input
              type="number"
              min="0"
              step="1"
              value={(form.quota || 0) / (1024 * 1024 * 1024)}
              onChange={(e) =>
                setForm({ ...form, quota: parseInt(e.target.value) * 1024 * 1024 * 1024 })
              }
              className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
            />
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-3">
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
          >
            {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
            Create User
          </button>
        </div>
      </form>
    </Modal>
  );
}

// ============================================================================

function QuotaDialog({
  user,
  onClose,
  onUpdated,
}: {
  user: User;
  onClose: () => void;
  onUpdated: () => void;
}) {
  const [gb, setGb] = useState(user.storage.quota / (1024 * 1024 * 1024));
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      await adminApi.updateQuota(user.id, gb * 1024 * 1024 * 1024);
      toast.success("Quota updated");
      onUpdated();
      onClose();
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <Modal open={true} onClose={onClose} title="Update Storage Quota" size="sm">
      <form onSubmit={handleSubmit}>
        <p className="mb-3 text-sm text-slate-500">
          Update quota for <strong>{user.full_name}</strong>
        </p>
        <p className="mb-4 text-xs text-slate-500">
          Currently using: {formatBytes(user.storage.used)}
        </p>
        <label className="mb-1.5 block text-sm font-medium">Quota (GB)</label>
        <input
          type="number"
          min="0"
          step="1"
          required
          value={gb}
          onChange={(e) => setGb(parseFloat(e.target.value) || 0)}
          className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        />
        <div className="mt-5 flex justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
          >
            {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
            Update
          </button>
        </div>
      </form>
    </Modal>
  );
}
