"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  UsersIcon,
  HardDriveIcon,
  FileIcon,
  FolderIcon,
  TrendingUpIcon,
  LogInIcon,
  UploadIcon,
  DownloadIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
} from "lucide-react";
import { adminApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import { formatBytes, cn } from "@/lib/utils";
import type { Analytics } from "@/types/api";

export default function AdminOverviewPage() {
  const [analytics, setAnalytics] = useState<Analytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    adminApi
      .getAnalytics()
      .then(setAnalytics)
      .catch((e) => toast.error(extractErrorMessage(e)))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
      </div>
    );
  }

  if (!analytics) {
    return <p className="text-slate-500">Failed to load analytics</p>;
  }

  const { users, storage, activity } = analytics;
  const storagePercent = storage.total_quota > 0
    ? Math.round((storage.total_used / storage.total_quota) * 100)
    : 0;

  return (
    <div className="space-y-6">
      {/* Top stats */}
      <section>
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wider text-slate-500">
          Users
        </h2>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <StatCard
            icon={<UsersIcon className="h-5 w-5" />}
            label="Total"
            value={users.total}
            color="from-blue-500 to-blue-600"
          />
          <StatCard
            icon={<CheckCircleIcon className="h-5 w-5" />}
            label="Active"
            value={users.active}
            color="from-green-500 to-emerald-600"
          />
          <StatCard
            icon={<ClockIcon className="h-5 w-5" />}
            label="Unverified"
            value={users.unverified}
            color="from-amber-500 to-orange-500"
          />
          <StatCard
            icon={<XCircleIcon className="h-5 w-5" />}
            label="Suspended"
            value={users.suspended}
            color="from-red-500 to-red-600"
          />
        </div>
        <div className="mt-3">
          <div className="flex items-center gap-2 text-sm text-slate-600 dark:text-slate-400">
            <TrendingUpIcon className="h-4 w-4 text-green-600" />
            <span>
              <span className="font-semibold text-slate-900 dark:text-white">
                +{users.new_this_month}
              </span>{" "}
              new users this month
            </span>
          </div>
        </div>
      </section>

      {/* Storage */}
      <section>
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wider text-slate-500">
          Storage
        </h2>
        <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-700 dark:bg-slate-800">
          <div className="mb-3 flex flex-wrap items-baseline justify-between gap-2">
            <div>
              <span className="text-2xl font-bold text-slate-900 dark:text-white">
                {formatBytes(storage.total_used)}
              </span>
              <span className="ml-2 text-sm text-slate-500">
                of {formatBytes(storage.total_quota)} total quota
              </span>
            </div>
            <span className="text-sm font-medium text-slate-500">{storagePercent}%</span>
          </div>
          <div className="h-2.5 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
            <div
              className="h-full bg-gradient-to-r from-sky-400 to-blue-600 transition-all"
              style={{ width: `${Math.min(100, storagePercent)}%` }}
            />
          </div>
          <div className="mt-4 grid gap-3 sm:grid-cols-2">
            <MiniStat
              icon={<FileIcon className="h-4 w-4" />}
              label="Total files"
              value={storage.files_count.toLocaleString()}
            />
            <MiniStat
              icon={<FolderIcon className="h-4 w-4" />}
              label="Total folders"
              value={storage.folders_count.toLocaleString()}
            />
          </div>
        </div>
      </section>

      {/* Today's activity */}
      <section>
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wider text-slate-500">
          Today&apos;s Activity
        </h2>
        <div className="grid gap-3 sm:grid-cols-3">
          <StatCard
            icon={<LogInIcon className="h-5 w-5" />}
            label="Logins"
            value={activity.logins_today}
            color="from-indigo-500 to-blue-600"
          />
          <StatCard
            icon={<UploadIcon className="h-5 w-5" />}
            label="Uploads"
            value={activity.uploads_today}
            color="from-green-500 to-emerald-600"
          />
          <StatCard
            icon={<DownloadIcon className="h-5 w-5" />}
            label="Downloads"
            value={activity.downloads_today}
            color="from-purple-500 to-fuchsia-600"
          />
        </div>
      </section>

      {/* Storage health alert */}
      {storagePercent >= 80 && (
        <div className="rounded-lg border border-amber-200 bg-amber-50 p-4 dark:border-amber-800/50 dark:bg-amber-900/20">
          <p className="text-sm font-medium text-amber-800 dark:text-amber-300">
            Storage quota usage is high
          </p>
          <p className="mt-1 text-xs text-amber-700 dark:text-amber-400">
            Consider increasing user quotas or cleaning up old data.
          </p>
        </div>
      )}
    </div>
  );
}

function StatCard({
  icon,
  label,
  value,
  color,
}: {
  icon: React.ReactNode;
  label: string;
  value: number;
  color: string;
}) {
  return (
    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-700 dark:bg-slate-800">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium uppercase tracking-wider text-slate-500">
          {label}
        </span>
        <div
          className={cn(
            "flex h-9 w-9 items-center justify-center rounded-lg bg-gradient-to-br text-white",
            color
          )}
        >
          {icon}
        </div>
      </div>
      <p className="mt-3 text-3xl font-bold text-slate-900 dark:text-white">
        {value.toLocaleString()}
      </p>
    </div>
  );
}

function MiniStat({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center gap-3 rounded-lg bg-slate-50 p-3 dark:bg-slate-900/50">
      <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-200 text-slate-600 dark:bg-slate-700 dark:text-slate-300">
        {icon}
      </div>
      <div>
        <p className="text-xs text-slate-500">{label}</p>
        <p className="text-base font-semibold text-slate-900 dark:text-white">{value}</p>
      </div>
    </div>
  );
}
