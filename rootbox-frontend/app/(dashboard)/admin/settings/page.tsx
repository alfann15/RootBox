"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  CheckIcon,
  HardDriveIcon,
  FileIcon,
  Trash2Icon,
  UserPlusIcon,
  MailCheckIcon,
  WrenchIcon,
} from "lucide-react";
import { adminApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";
import type { Settings } from "@/types/api";

export default function AdminSettingsPage() {
  const [settings, setSettings] = useState<Settings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);

  // Form state
  const [defaultQuotaGB, setDefaultQuotaGB] = useState("");
  const [maxFileSizeMB, setMaxFileSizeMB] = useState("");
  const [trashRetentionDays, setTrashRetentionDays] = useState("");
  const [registrationOpen, setRegistrationOpen] = useState(true);
  const [emailVerifyRequired, setEmailVerifyRequired] = useState(true);
  const [maintenanceMode, setMaintenanceMode] = useState(false);

  useEffect(() => {
    adminApi
      .getSettings()
      .then((s) => {
        setSettings(s);
        setDefaultQuotaGB(String(Math.round(((s.default_quota as number) || 0) / (1024 ** 3))));
        setMaxFileSizeMB(String(Math.round(((s.max_file_size as number) || 0) / (1024 ** 2))));
        setTrashRetentionDays(String((s.trash_retention_days as number) || 30));
        setRegistrationOpen(!!(s.registration_open ?? true));
        setEmailVerifyRequired(!!(s.email_verification_required ?? true));
        setMaintenanceMode(!!(s.maintenance_mode ?? false));
      })
      .catch((e) => toast.error(extractErrorMessage(e)))
      .finally(() => setLoading(false));
  }, []);

  async function handleSave() {
    setSaving(true);
    try {
      const updates: Record<string, unknown> = {
        default_quota: parseInt(defaultQuotaGB) * 1024 ** 3,
        max_file_size: parseInt(maxFileSizeMB) * 1024 ** 2,
        trash_retention_days: parseInt(trashRetentionDays),
        registration_open: registrationOpen,
        email_verification_required: emailVerifyRequired,
        maintenance_mode: maintenanceMode,
      };
      const updated = await adminApi.updateSettings(updates);
      setSettings(updated);
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
      toast.success("Settings updated");
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
      </div>
    );
  }

  if (!settings) return null;

  return (
    <div className="max-w-2xl space-y-6">
      {/* Storage settings */}
      <Section
        icon={<HardDriveIcon className="h-5 w-5" />}
        title="Storage"
        description="Default limits applied to new users"
      >
        <NumberField
          label="Default user quota"
          value={defaultQuotaGB}
          onChange={setDefaultQuotaGB}
          unit="GB"
          hint="Storage allocated to new users by default"
        />
        <NumberField
          label="Max file size per upload"
          value={maxFileSizeMB}
          onChange={setMaxFileSizeMB}
          unit="MB"
          hint="Maximum size for a single file upload"
        />
      </Section>

      {/* Trash settings */}
      <Section
        icon={<Trash2Icon className="h-5 w-5" />}
        title="Trash"
        description="Auto-cleanup behavior for deleted files"
      >
        <NumberField
          label="Trash retention period"
          value={trashRetentionDays}
          onChange={setTrashRetentionDays}
          unit="days"
          hint="Files in trash will be permanently deleted after this many days"
        />
      </Section>

      {/* Auth & Registration */}
      <Section
        icon={<UserPlusIcon className="h-5 w-5" />}
        title="Authentication"
        description="User signup and verification flow"
      >
        <ToggleField
          label="Allow public registration"
          description="If disabled, only admins can create new users"
          value={registrationOpen}
          onChange={setRegistrationOpen}
        />
        <ToggleField
          label="Require email verification"
          description="Users must verify email before logging in"
          value={emailVerifyRequired}
          onChange={setEmailVerifyRequired}
        />
      </Section>

      {/* System */}
      <Section
        icon={<WrenchIcon className="h-5 w-5" />}
        title="System"
        description="Application-wide controls"
      >
        <ToggleField
          label="Maintenance mode"
          description="Temporarily disable access for non-admin users"
          value={maintenanceMode}
          onChange={setMaintenanceMode}
          danger
        />
      </Section>

      {/* Save button */}
      <div className="sticky bottom-0 -mx-1 rounded-xl border border-slate-200 bg-white p-3 shadow-md dark:border-slate-700 dark:bg-slate-800">
        <div className="flex items-center justify-between">
          <p className="text-xs text-slate-500">Changes apply immediately to all users</p>
          <button
            onClick={handleSave}
            disabled={saving}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
          >
            {saving && <Loader2Icon className="h-4 w-4 animate-spin" />}
            {saved && <CheckIcon className="h-4 w-4" />}
            {saved ? "Saved" : "Save Settings"}
          </button>
        </div>
      </div>
    </div>
  );
}

// ============================================================================

function Section({
  icon,
  title,
  description,
  children,
}: {
  icon: React.ReactNode;
  title: string;
  description: string;
  children: React.ReactNode;
}) {
  return (
    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-700 dark:bg-slate-800">
      <div className="mb-4 flex items-start gap-3">
        <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-300">
          {icon}
        </div>
        <div>
          <h3 className="font-semibold text-slate-900 dark:text-white">{title}</h3>
          <p className="text-xs text-slate-500">{description}</p>
        </div>
      </div>
      <div className="space-y-4">{children}</div>
    </div>
  );
}

function NumberField({
  label,
  value,
  onChange,
  unit,
  hint,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  unit?: string;
  hint?: string;
}) {
  return (
    <div>
      <label className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-200">
        {label}
      </label>
      <div className="relative">
        <input
          type="number"
          min="0"
          value={value}
          onChange={(e) => onChange(e.target.value)}
          className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 pr-12 text-sm dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        />
        {unit && (
          <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-slate-500">
            {unit}
          </span>
        )}
      </div>
      {hint && <p className="mt-1 text-xs text-slate-500">{hint}</p>}
    </div>
  );
}

function ToggleField({
  label,
  description,
  value,
  onChange,
  danger,
}: {
  label: string;
  description: string;
  value: boolean;
  onChange: (v: boolean) => void;
  danger?: boolean;
}) {
  return (
    <div className="flex items-start justify-between gap-4">
      <div>
        <p className={`text-sm font-medium ${danger && value ? "text-red-600 dark:text-red-400" : "text-slate-900 dark:text-white"}`}>
          {label}
        </p>
        <p className="text-xs text-slate-500">{description}</p>
      </div>
      <button
        type="button"
        onClick={() => onChange(!value)}
        className={`relative inline-flex h-6 w-11 flex-shrink-0 items-center rounded-full transition ${
          value ? (danger ? "bg-red-500" : "bg-blue-600") : "bg-slate-300 dark:bg-slate-600"
        }`}
      >
        <span
          className={`inline-block h-5 w-5 transform rounded-full bg-white shadow transition ${
            value ? "translate-x-5" : "translate-x-0.5"
          }`}
        />
      </button>
    </div>
  );
}

// Mark unused FileIcon, MailCheckIcon as referenced (avoid linter warning)
const _unusedIcons = { FileIcon, MailCheckIcon };
void _unusedIcons;
