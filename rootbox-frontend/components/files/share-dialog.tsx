"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  CopyIcon,
  CheckIcon,
  GlobeIcon,
  LockIcon,
  CalendarIcon,
  EyeIcon,
  DownloadIcon,
} from "lucide-react";
import { Modal } from "@/components/ui/modal";
import { shareApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { cn } from "@/lib/utils";
import type { Share, FileItem } from "@/types/api";

interface ShareDialogProps {
  open: boolean;
  onClose: () => void;
  // Either file or folder yang di-share
  target:
    | { type: "file"; id: string; name: string; mime?: string }
    | { type: "folder"; id: string; name: string }
    | null;
}

type Permission = "view" | "download" | "edit";

export function ShareDialog({ open, onClose, target }: ShareDialogProps) {
  const [share, setShare] = useState<Share | null>(null);
  const [creating, setCreating] = useState(false);
  const [copied, setCopied] = useState(false);

  // Form state
  const [usePassword, setUsePassword] = useState(false);
  const [password, setPassword] = useState("");
  const [useExpiry, setUseExpiry] = useState(false);
  const [expiryDate, setExpiryDate] = useState("");
  const [permission, setPermission] = useState<Permission>("download");

  // Reset state when dialog opens with new target
  useEffect(() => {
    if (open) {
      setShare(null);
      setUsePassword(false);
      setPassword("");
      setUseExpiry(false);
      setExpiryDate(defaultExpiry());
      setPermission("download");
      setCopied(false);
    }
  }, [open, target]);

  if (!target) return null;

  async function handleCreate() {
    if (!target) return;
    setCreating(true);
    try {
      const newShare = await shareApi.create({
        file_id: target.type === "file" ? target.id : undefined,
        folder_id: target.type === "folder" ? target.id : undefined,
        is_public: true,
        permission,
        password: usePassword && password ? password : undefined,
        expires_at: useExpiry && expiryDate
          ? new Date(expiryDate).toISOString()
          : undefined,
      });
      setShare(newShare);
      toast.success("Share link created!");
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setCreating(false);
    }
  }

  async function handleCopy() {
    if (!share) return;
    try {
      await navigator.clipboard.writeText(share.url);
      setCopied(true);
      toast.success("Link copied to clipboard");
      setTimeout(() => setCopied(false), 2000);
    } catch {
      toast.error("Failed to copy");
    }
  }

  return (
    <Modal open={open} onClose={onClose} title={target.type === "folder" ? "Share folder" : "Share file"} size="md">
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50 p-3 dark:border-slate-700 dark:bg-slate-900/50">
        <p className="text-xs uppercase tracking-wider text-slate-500">
          Sharing {target.type}
        </p>
        <p className="mt-1 truncate font-medium text-slate-900 dark:text-white">
          {target.name}
        </p>
      </div>

      {!share ? (
        <CreateForm
          permission={permission}
          onPermissionChange={setPermission}
          usePassword={usePassword}
          onUsePasswordChange={setUsePassword}
          password={password}
          onPasswordChange={setPassword}
          useExpiry={useExpiry}
          onUseExpiryChange={setUseExpiry}
          expiryDate={expiryDate}
          onExpiryDateChange={setExpiryDate}
          creating={creating}
          onCreate={handleCreate}
          onCancel={onClose}
        />
      ) : (
        <CreatedView
          share={share}
          copied={copied}
          onCopy={handleCopy}
          onClose={onClose}
        />
      )}
    </Modal>
  );
}

// =============================================================================

function CreateForm({
  permission,
  onPermissionChange,
  usePassword,
  onUsePasswordChange,
  password,
  onPasswordChange,
  useExpiry,
  onUseExpiryChange,
  expiryDate,
  onExpiryDateChange,
  creating,
  onCreate,
  onCancel,
}: {
  permission: Permission;
  onPermissionChange: (p: Permission) => void;
  usePassword: boolean;
  onUsePasswordChange: (v: boolean) => void;
  password: string;
  onPasswordChange: (v: string) => void;
  useExpiry: boolean;
  onUseExpiryChange: (v: boolean) => void;
  expiryDate: string;
  onExpiryDateChange: (v: string) => void;
  creating: boolean;
  onCreate: () => void;
  onCancel: () => void;
}) {
  return (
    <div className="space-y-4">
      {/* Permission */}
      <div>
        <label className="mb-2 block text-sm font-medium text-slate-700 dark:text-slate-200">
          Permission
        </label>
        <div className="grid grid-cols-2 gap-2">
          <PermissionButton
            label="View only"
            description="Recipient can view but not download"
            icon={<EyeIcon className="h-4 w-4" />}
            active={permission === "view"}
            onClick={() => onPermissionChange("view")}
          />
          <PermissionButton
            label="Download"
            description="Recipient can view and download"
            icon={<DownloadIcon className="h-4 w-4" />}
            active={permission === "download"}
            onClick={() => onPermissionChange("download")}
          />
        </div>
      </div>

      {/* Password */}
      <div>
        <label className="flex items-center gap-2 text-sm font-medium text-slate-700 dark:text-slate-200">
          <input
            type="checkbox"
            checked={usePassword}
            onChange={(e) => onUsePasswordChange(e.target.checked)}
            className="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
          />
          <LockIcon className="h-4 w-4" />
          Protect with password
        </label>
        {usePassword && (
          <input
            type="text"
            autoFocus
            value={password}
            onChange={(e) => onPasswordChange(e.target.value)}
            placeholder="Enter password"
            className="mt-2 block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />
        )}
      </div>

      {/* Expiry */}
      <div>
        <label className="flex items-center gap-2 text-sm font-medium text-slate-700 dark:text-slate-200">
          <input
            type="checkbox"
            checked={useExpiry}
            onChange={(e) => onUseExpiryChange(e.target.checked)}
            className="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
          />
          <CalendarIcon className="h-4 w-4" />
          Set expiration date
        </label>
        {useExpiry && (
          <input
            type="datetime-local"
            value={expiryDate}
            onChange={(e) => onExpiryDateChange(e.target.value)}
            className="mt-2 block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />
        )}
      </div>

      <div className="flex justify-end gap-2 pt-2">
        <button
          onClick={onCancel}
          className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600"
        >
          Cancel
        </button>
        <button
          onClick={onCreate}
          disabled={creating || (usePassword && password.length < 4)}
          className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
        >
          {creating && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Create Link
        </button>
      </div>
    </div>
  );
}

function PermissionButton({
  label,
  description,
  icon,
  active,
  onClick,
}: {
  label: string;
  description: string;
  icon: React.ReactNode;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <button
      onClick={onClick}
      className={cn(
        "flex flex-col items-start rounded-lg border p-3 text-left transition",
        active
          ? "border-blue-500 bg-blue-50 ring-2 ring-blue-500/20 dark:border-blue-400 dark:bg-blue-900/20"
          : "border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:hover:bg-slate-700/50"
      )}
    >
      <div
        className={cn(
          "mb-1 flex items-center gap-1.5 text-sm font-medium",
          active ? "text-blue-700 dark:text-blue-300" : "text-slate-900 dark:text-white"
        )}
      >
        {icon}
        {label}
      </div>
      <p className="text-xs text-slate-500">{description}</p>
    </button>
  );
}

// =============================================================================

function CreatedView({
  share,
  copied,
  onCopy,
  onClose,
}: {
  share: Share;
  copied: boolean;
  onCopy: () => void;
  onClose: () => void;
}) {
  return (
    <div>
      <div className="mb-4 rounded-lg border border-green-200 bg-green-50 p-4 dark:border-green-800 dark:bg-green-900/20">
        <div className="flex items-center gap-2 text-sm font-medium text-green-700 dark:text-green-300">
          <GlobeIcon className="h-4 w-4" />
          Share link created
        </div>
        <div className="mt-3 flex gap-2">
          <input
            readOnly
            value={share.url}
            onClick={(e) => (e.target as HTMLInputElement).select()}
            className="flex-1 rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs text-slate-900 dark:border-slate-600 dark:bg-slate-800 dark:text-white"
          />
          <button
            onClick={onCopy}
            className={cn(
              "flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium transition",
              copied
                ? "bg-green-600 text-white"
                : "bg-blue-600 text-white hover:bg-blue-700"
            )}
          >
            {copied ? (
              <>
                <CheckIcon className="h-4 w-4" /> Copied
              </>
            ) : (
              <>
                <CopyIcon className="h-4 w-4" /> Copy
              </>
            )}
          </button>
        </div>
      </div>

      <div className="mb-5 space-y-2 text-sm">
        <DetailRow label="Permission" value={share.permission} />
        <DetailRow label="Password" value={share.has_password ? "Yes" : "No"} />
        <DetailRow
          label="Expires"
          value={
            share.expires_at
              ? new Date(share.expires_at).toLocaleString()
              : "Never"
          }
        />
      </div>

      <div className="flex justify-end">
        <button
          onClick={onClose}
          className="rounded-lg bg-slate-100 px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-200 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600"
        >
          Done
        </button>
      </div>
    </div>
  );
}

function DetailRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between">
      <span className="text-slate-500">{label}</span>
      <span className="font-medium text-slate-900 capitalize dark:text-white">
        {value}
      </span>
    </div>
  );
}

function defaultExpiry(): string {
  // Default 7 days from now, formatted for datetime-local
  const d = new Date();
  d.setDate(d.getDate() + 7);
  // Strip seconds & timezone
  const pad = (n: number) => n.toString().padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
