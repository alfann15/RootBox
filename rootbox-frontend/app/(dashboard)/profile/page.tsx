"use client";

import { useEffect, useState, useRef, type FormEvent } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  UserIcon,
  KeyIcon,
  HardDriveIcon,
  HistoryIcon,
  CheckIcon,
  CameraIcon,
  Trash2Icon,
  ShieldIcon,
} from "lucide-react";
import { useAuthStore } from "@/store/auth";
import { userApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { usePageTitle } from "@/hooks/use-page-title";
import { formatBytes, formatRelativeTime, cn } from "@/lib/utils";
import { UserAvatar } from "@/components/ui/user-avatar";
import { TwoFactorSettings } from "@/components/auth/two-factor-settings";
import type { ActivityLog } from "@/types/api";

type Tab = "profile" | "security" | "storage" | "activity";

export default function ProfilePage() {
  usePageTitle("Profile");
  const [tab, setTab] = useState<Tab>("profile");

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">My Profile</h1>
        <p className="mt-1 text-sm text-slate-500">
          Manage your account information and security settings.
        </p>
      </div>

      <div className="mb-6 flex flex-wrap gap-1 border-b border-slate-200 dark:border-slate-700">
        <TabButton active={tab === "profile"} onClick={() => setTab("profile")}>
          <UserIcon className="h-4 w-4" />
          Profile
        </TabButton>
        <TabButton active={tab === "security"} onClick={() => setTab("security")}>
          <ShieldIcon className="h-4 w-4" />
          Security
        </TabButton>
        <TabButton active={tab === "storage"} onClick={() => setTab("storage")}>
          <HardDriveIcon className="h-4 w-4" />
          Storage
        </TabButton>
        <TabButton active={tab === "activity"} onClick={() => setTab("activity")}>
          <HistoryIcon className="h-4 w-4" />
          Activity
        </TabButton>
      </div>

      <div className="rounded-2xl border border-slate-200 bg-white p-6 dark:border-slate-700 dark:bg-slate-800">
        {tab === "profile" && <ProfileTab />}
        {tab === "security" && <SecurityTab />}
        {tab === "storage" && <StorageTab />}
        {tab === "activity" && <ActivityTab />}
      </div>
    </div>
  );
}

function TabButton({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      onClick={onClick}
      className={cn(
        "flex items-center gap-2 border-b-2 px-4 py-2 text-sm font-medium transition -mb-px",
        active
          ? "border-blue-600 text-blue-600 dark:text-blue-400"
          : "border-transparent text-slate-500 hover:text-slate-700 dark:hover:text-slate-200"
      )}
    >
      {children}
    </button>
  );
}

// ============================================================================
// Profile Tab
// ============================================================================

function ProfileTab() {
  const user = useAuthStore((s) => s.user);
  const setUser = useAuthStore((s) => s.setUser);
  const fetchMe = useAuthStore((s) => s.fetchMe);
  const [fullName, setFullName] = useState(user?.full_name || "");
  const [email, setEmail] = useState(user?.email || "");
  const [loading, setLoading] = useState(false);
  const [saved, setSaved] = useState(false);

  // Avatar upload
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [avatarUploading, setAvatarUploading] = useState(false);
  const [avatarKey, setAvatarKey] = useState(0); // bump untuk force refresh

  useEffect(() => {
    if (user) {
      setFullName(user.full_name);
      setEmail(user.email);
    }
  }, [user]);

  if (!user) return null;

  async function handleAvatarUpload(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;

    if (!file.type.startsWith("image/")) {
      toast.error("Avatar must be an image");
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      toast.error("Avatar must be smaller than 5MB");
      return;
    }

    setAvatarUploading(true);
    try {
      await userApi.uploadAvatar(file);
      toast.success("Avatar updated");
      setAvatarKey((k) => k + 1);
      // Re-fetch user (avatar_url updated)
      await fetchMe();
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setAvatarUploading(false);
      if (fileInputRef.current) fileInputRef.current.value = "";
    }
  }

  async function handleAvatarDelete() {
    if (!confirm("Remove your avatar?")) return;
    try {
      await userApi.deleteAvatar();
      toast.success("Avatar removed");
      setAvatarKey((k) => k + 1);
      await fetchMe();
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  }

  async function handleSave(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      const updates: { full_name?: string; email?: string } = {};
      if (fullName !== user!.full_name) updates.full_name = fullName;
      if (email !== user!.email) updates.email = email;

      if (Object.keys(updates).length === 0) {
        toast.info("No changes to save");
        return;
      }

      const updated = await userApi.updateProfile(updates);
      setUser(updated);
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);

      if (updates.email) {
        toast.success("Email updated. Please verify your new email address.");
      } else {
        toast.success("Profile updated");
      }
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  const isUnchanged = fullName === user.full_name && email === user.email;
  const hasAvatar = !!user.avatar_url;

  return (
    <form onSubmit={handleSave} className="max-w-md space-y-4">
      {/* Avatar upload */}
      <div className="mb-4 flex items-center gap-4">
        <div className="group relative">
          <UserAvatar
            userId="me"
            hasAvatar={hasAvatar}
            fullName={user.full_name}
            size={80}
            cacheKey={avatarKey}
          />
          <button
            type="button"
            onClick={() => fileInputRef.current?.click()}
            disabled={avatarUploading}
            className="absolute inset-0 flex items-center justify-center rounded-full bg-black/50 text-white opacity-0 transition group-hover:opacity-100 disabled:cursor-not-allowed"
            aria-label="Change avatar"
          >
            {avatarUploading ? (
              <Loader2Icon className="h-6 w-6 animate-spin" />
            ) : (
              <CameraIcon className="h-6 w-6" />
            )}
          </button>
          <input
            ref={fileInputRef}
            type="file"
            accept="image/*"
            className="hidden"
            onChange={handleAvatarUpload}
          />
        </div>
        <div>
          <p className="font-semibold text-slate-900 dark:text-white">{user.full_name}</p>
          <p className="text-sm text-slate-500">@{user.username}</p>
          {user.role === "admin" && (
            <span className="mt-1 inline-block rounded-md bg-purple-100 px-2 py-0.5 text-xs font-semibold text-purple-700 dark:bg-purple-900/30 dark:text-purple-300">
              Administrator
            </span>
          )}
          <div className="mt-2 flex gap-2">
            <button
              type="button"
              onClick={() => fileInputRef.current?.click()}
              disabled={avatarUploading}
              className="text-xs font-medium text-blue-600 hover:underline disabled:opacity-50"
            >
              Upload photo
            </button>
            {hasAvatar && (
              <button
                type="button"
                onClick={handleAvatarDelete}
                className="flex items-center gap-0.5 text-xs font-medium text-red-600 hover:underline"
              >
                <Trash2Icon className="h-3 w-3" />
                Remove
              </button>
            )}
          </div>
        </div>
      </div>

      <Field label="Username" value={user.username} readOnly hint="Cannot be changed" />

      <Field label="Full Name" value={fullName} onChange={setFullName} required />

      <Field
        label="Email"
        type="email"
        value={email}
        onChange={setEmail}
        required
        hint={
          email !== user.email
            ? "Changing email requires re-verification"
            : user.status === "unverified"
            ? "Email not verified yet"
            : undefined
        }
      />

      <div className="flex justify-end pt-2">
        <button
          type="submit"
          disabled={loading || isUnchanged}
          className="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
        >
          {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          {saved && <CheckIcon className="h-4 w-4" />}
          {saved ? "Saved" : "Save Changes"}
        </button>
      </div>
    </form>
  );
}

// ============================================================================
// Security Tab (gabung password + 2FA)
// ============================================================================

function SecurityTab() {
  return (
    <div className="space-y-6">
      <TwoFactorSettings />

      <div className="border-t border-slate-200 pt-6 dark:border-slate-700">
        <PasswordTab />
      </div>
    </div>
  );
}

// ============================================================================
// Password Tab
// ============================================================================

function PasswordTab() {
  const [current, setCurrent] = useState("");
  const [newPwd, setNewPwd] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (newPwd !== confirm) {
      toast.error("New passwords do not match");
      return;
    }
    if (newPwd === current) {
      toast.error("New password must be different from current");
      return;
    }
    setLoading(true);
    try {
      await userApi.changePassword(current, newPwd);
      toast.success("Password changed. Please login again on other devices.");
      setCurrent("");
      setNewPwd("");
      setConfirm("");
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="max-w-md space-y-4">
      <h3 className="text-base font-semibold text-slate-900 dark:text-white">
        Change Password
      </h3>
      <p className="text-sm text-slate-500">
        After changing password, you&apos;ll be logged out from all other sessions.
      </p>

      <Field
        label="Current Password"
        type="password"
        value={current}
        onChange={setCurrent}
        required
        autoComplete="current-password"
      />
      <Field
        label="New Password"
        type="password"
        value={newPwd}
        onChange={setNewPwd}
        required
        autoComplete="new-password"
        hint="Min 8 characters with letters and numbers"
      />
      <Field
        label="Confirm New Password"
        type="password"
        value={confirm}
        onChange={setConfirm}
        required
        autoComplete="new-password"
      />

      <div className="flex justify-end pt-2">
        <button
          type="submit"
          disabled={loading || !current || !newPwd || !confirm}
          className="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
        >
          {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Change Password
        </button>
      </div>
    </form>
  );
}

// ============================================================================
// Storage Tab
// ============================================================================

function StorageTab() {
  const user = useAuthStore((s) => s.user);
  if (!user) return null;

  const used = user.storage.used;
  const quota = user.storage.quota;
  const pct = user.storage.percentage;
  const free = quota - used;

  const colorClass =
    pct >= 90
      ? "from-red-400 to-red-600"
      : pct >= 75
      ? "from-amber-400 to-orange-500"
      : "from-sky-400 to-blue-600";

  return (
    <div className="max-w-xl space-y-6">
      <div>
        <h3 className="text-base font-semibold text-slate-900 dark:text-white">
          Storage Usage
        </h3>
        <p className="mt-1 text-sm text-slate-500">
          Files in trash are still counted until permanently deleted.
        </p>
      </div>

      <div>
        <div className="mb-2 flex items-baseline justify-between">
          <span className="text-2xl font-bold text-slate-900 dark:text-white">
            {formatBytes(used)}
          </span>
          <span className="text-sm text-slate-500">of {formatBytes(quota)} used</span>
        </div>
        <div className="h-3 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
          <div
            className={cn("h-full bg-gradient-to-r transition-all", colorClass)}
            style={{ width: `${Math.min(100, pct)}%` }}
          />
        </div>
        <p className="mt-2 text-xs text-slate-500">
          {pct}% used · {formatBytes(free)} free
        </p>
      </div>

      <div className="grid gap-3 sm:grid-cols-3">
        <StatCard label="Used" value={formatBytes(used)} color="text-blue-600" />
        <StatCard label="Free" value={formatBytes(free)} color="text-green-600" />
        <StatCard label="Quota" value={formatBytes(quota)} color="text-slate-600" />
      </div>

      {pct >= 90 && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm dark:border-red-800/50 dark:bg-red-900/20">
          <p className="font-medium text-red-700 dark:text-red-300">
            Storage almost full
          </p>
          <p className="mt-1 text-xs text-red-600 dark:text-red-400">
            Empty trash or delete files to free up space.
          </p>
        </div>
      )}
    </div>
  );
}

function StatCard({ label, value, color }: { label: string; value: string; color: string }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-700 dark:bg-slate-900/50">
      <p className="text-xs uppercase tracking-wider text-slate-500">{label}</p>
      <p className={cn("mt-1 text-lg font-bold", color)}>{value}</p>
    </div>
  );
}

// ============================================================================
// Activity Tab
// ============================================================================

const actionLabels: Record<string, { label: string; color: string }> = {
  "user.register": { label: "Account created", color: "text-green-600" },
  "user.login": { label: "Logged in", color: "text-slate-600" },
  "user.login_failed": { label: "Failed login attempt", color: "text-red-600" },
  "user.logout": { label: "Logged out", color: "text-slate-600" },
  "user.password_changed": { label: "Password changed", color: "text-amber-600" },
  "user.password_reset_requested": { label: "Password reset requested", color: "text-amber-600" },
  "user.password_reset_completed": { label: "Password reset", color: "text-amber-600" },
  "user.email_verified": { label: "Email verified", color: "text-green-600" },
  "user.email_changed": { label: "Email changed", color: "text-amber-600" },
  "user.profile_updated": { label: "Profile updated", color: "text-slate-600" },
};

function ActivityTab() {
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    userApi
      .getActivity(1, 50)
      .then((resp) => setLogs(resp.data || []))
      .catch((err) => toast.error(extractErrorMessage(err)))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <div className="flex h-32 items-center justify-center">
        <Loader2Icon className="h-6 w-6 animate-spin text-blue-500" />
      </div>
    );
  }

  if (logs.length === 0) {
    return (
      <div className="text-center py-8">
        <HistoryIcon className="mx-auto h-10 w-10 text-slate-300" />
        <p className="mt-2 text-sm text-slate-500">No activity yet</p>
      </div>
    );
  }

  return (
    <div>
      <h3 className="mb-4 text-base font-semibold text-slate-900 dark:text-white">
        Recent Activity
      </h3>
      <div className="space-y-2">
        {logs.map((log) => {
          const cfg = actionLabels[log.action] || { label: log.action, color: "text-slate-600" };
          return (
            <div
              key={log.id}
              className="flex items-start justify-between gap-4 rounded-lg border border-slate-200 bg-slate-50 p-3 dark:border-slate-700 dark:bg-slate-900/50"
            >
              <div>
                <p className={cn("text-sm font-medium", cfg.color)}>{cfg.label}</p>
                {log.ip_address && (
                  <p className="mt-0.5 text-xs text-slate-500">From {log.ip_address}</p>
                )}
              </div>
              <span className="flex-shrink-0 text-xs text-slate-400">
                {formatRelativeTime(log.created_at)}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

// ============================================================================
// Helpers
// ============================================================================

function Field({
  label,
  type = "text",
  value,
  onChange,
  hint,
  required,
  readOnly,
  autoComplete,
}: {
  label: string;
  type?: string;
  value: string;
  onChange?: (v: string) => void;
  hint?: string;
  required?: boolean;
  readOnly?: boolean;
  autoComplete?: string;
}) {
  return (
    <div>
      <label className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-200">
        {label}
      </label>
      <input
        type={type}
        value={value}
        onChange={(e) => onChange?.(e.target.value)}
        required={required}
        readOnly={readOnly}
        autoComplete={autoComplete}
        className={cn(
          "block w-full rounded-lg border px-3 py-2 text-sm transition focus:ring-2 focus:ring-blue-500/20",
          readOnly
            ? "border-slate-200 bg-slate-100 text-slate-500 dark:border-slate-700 dark:bg-slate-900/50"
            : "border-slate-300 bg-white text-slate-900 focus:border-blue-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        )}
      />
      {hint && (
        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">{hint}</p>
      )}
    </div>
  );
}
