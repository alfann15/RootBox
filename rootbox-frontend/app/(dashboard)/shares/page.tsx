"use client";

import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  Share2Icon,
  CopyIcon,
  CheckIcon,
  Trash2Icon,
  EyeIcon,
  DownloadIcon,
  LockIcon,
  ClockIcon,
  GlobeIcon,
} from "lucide-react";
import { ConfirmDialog } from "@/components/ui/dialogs";
import { shareApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { usePageTitle } from "@/hooks/use-page-title";
import { formatRelativeTime, formatDate, cn } from "@/lib/utils";
import type { Share } from "@/types/api";

export default function SharesPage() {
  usePageTitle("My Shares");
  const [shares, setShares] = useState<Share[]>([]);
  const [loading, setLoading] = useState(true);
  const [revokeTarget, setRevokeTarget] = useState<Share | null>(null);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const resp = await shareApi.list(1, 100);
      setShares(resp.data || []);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function handleCopy(share: Share) {
    try {
      await navigator.clipboard.writeText(share.url);
      setCopiedId(share.id);
      toast.success("Link copied");
      setTimeout(() => setCopiedId(null), 2000);
    } catch {
      toast.error("Failed to copy");
    }
  }

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">My Shares</h1>
        <p className="mt-1 text-sm text-slate-500">
          Manage all share links you&apos;ve created.
        </p>
      </div>

      {loading ? (
        <div className="flex h-64 items-center justify-center">
          <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
        </div>
      ) : shares.length === 0 ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <Share2Icon className="mx-auto h-12 w-12 text-slate-300" />
          <p className="mt-3 text-slate-500">No shares yet</p>
          <p className="text-xs text-slate-400">
            Right-click a file or use the menu to share
          </p>
        </div>
      ) : (
        <div className="space-y-2">
          {shares.map((share) => (
            <ShareRow
              key={share.id}
              share={share}
              copied={copiedId === share.id}
              onCopy={() => handleCopy(share)}
              onRevoke={() => setRevokeTarget(share)}
            />
          ))}
        </div>
      )}

      {revokeTarget && (
        <ConfirmDialog
          open={!!revokeTarget}
          onClose={() => setRevokeTarget(null)}
          title="Revoke share link?"
          message="The link will become invalid immediately. Anyone trying to access it will see an error."
          confirmText="Revoke"
          danger
          onConfirm={async () => {
            try {
              await shareApi.revoke(revokeTarget.id);
              toast.success("Share revoked");
              load();
            } catch (e) {
              toast.error(extractErrorMessage(e));
            }
          }}
        />
      )}
    </div>
  );
}

function ShareRow({
  share,
  copied,
  onCopy,
  onRevoke,
}: {
  share: Share;
  copied: boolean;
  onCopy: () => void;
  onRevoke: () => void;
}) {
  const expired = share.expires_at && new Date(share.expires_at) < new Date();
  const status = expired ? "expired" : share.is_public ? "public" : "private";

  return (
    <div className="flex flex-wrap items-start gap-3 rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-800">
      <div className="min-w-0 flex-1">
        <div className="mb-2 flex flex-wrap items-center gap-2">
          <StatusBadge status={status} />
          <PermissionBadge permission={share.permission} />
          {share.has_password && (
            <span className="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">
              <LockIcon className="h-3 w-3" />
              Password protected
            </span>
          )}
        </div>

        <div className="mb-2 flex items-center gap-2">
          <input
            readOnly
            value={share.url}
            onClick={(e) => (e.target as HTMLInputElement).select()}
            className="min-w-0 flex-1 rounded-md border border-slate-200 bg-slate-50 px-3 py-1.5 font-mono text-xs text-slate-700 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-300"
          />
          <button
            onClick={onCopy}
            className={cn(
              "flex items-center gap-1 rounded-md px-3 py-1.5 text-xs font-medium transition",
              copied
                ? "bg-green-600 text-white"
                : "bg-slate-100 text-slate-700 hover:bg-slate-200 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600"
            )}
          >
            {copied ? (
              <>
                <CheckIcon className="h-3.5 w-3.5" /> Copied
              </>
            ) : (
              <>
                <CopyIcon className="h-3.5 w-3.5" /> Copy
              </>
            )}
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500">
          <span>
            <EyeIcon className="mr-1 inline h-3 w-3" />
            {share.view_count} view{share.view_count !== 1 && "s"}
          </span>
          <span>
            <DownloadIcon className="mr-1 inline h-3 w-3" />
            {share.download_count} download
            {share.download_count !== 1 && "s"}
          </span>
          {share.expires_at && (
            <span title={formatDate(share.expires_at)}>
              <ClockIcon className="mr-1 inline h-3 w-3" />
              {expired ? "Expired" : "Expires"}{" "}
              {formatRelativeTime(share.expires_at)}
            </span>
          )}
          <span>Created {formatRelativeTime(share.created_at)}</span>
        </div>
      </div>

      <button
        onClick={onRevoke}
        className="flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-medium text-red-600 hover:bg-red-100 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-400 dark:hover:bg-red-900/40"
      >
        <Trash2Icon className="h-3.5 w-3.5" />
        Revoke
      </button>
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  const config = {
    public: {
      label: "Public",
      icon: <GlobeIcon className="h-3 w-3" />,
      cls: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-300",
    },
    private: {
      label: "Private",
      icon: <LockIcon className="h-3 w-3" />,
      cls: "bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-200",
    },
    expired: {
      label: "Expired",
      icon: <ClockIcon className="h-3 w-3" />,
      cls: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300",
    },
  }[status] || {
    label: status,
    icon: null,
    cls: "bg-slate-100",
  };
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium",
        config.cls
      )}
    >
      {config.icon}
      {config.label}
    </span>
  );
}

function PermissionBadge({ permission }: { permission: string }) {
  const labels: Record<string, string> = {
    view: "View only",
    download: "Download",
    edit: "Edit",
  };
  return (
    <span className="inline-flex items-center rounded-full bg-blue-100 px-2 py-0.5 text-xs font-medium text-blue-700 dark:bg-blue-900/30 dark:text-blue-300">
      {labels[permission] || permission}
    </span>
  );
}
