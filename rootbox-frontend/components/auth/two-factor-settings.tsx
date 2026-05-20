"use client";

import { useEffect, useState, type FormEvent } from "react";
import { toast } from "sonner";
import {
  Loader2Icon,
  ShieldCheckIcon,
  ShieldOffIcon,
  KeyIcon,
  CopyIcon,
  CheckIcon,
  AlertTriangleIcon,
} from "lucide-react";
import { Modal } from "@/components/ui/modal";
import { userApi } from "@/lib/api/admin";
import { extractErrorMessage } from "@/lib/api/client";

type Status = "loading" | "disabled" | "enabled";

export function TwoFactorSettings() {
  const [status, setStatus] = useState<Status>("loading");
  const [info, setInfo] = useState<{
    enabled: boolean;
    backup_codes_remaining: number;
    enabled_at?: string;
  } | null>(null);
  const [setupOpen, setSetupOpen] = useState(false);
  const [disableOpen, setDisableOpen] = useState(false);

  async function load() {
    try {
      const s = await userApi.get2FAStatus();
      setInfo(s);
      setStatus(s.enabled ? "enabled" : "disabled");
    } catch (err) {
      toast.error(extractErrorMessage(err));
      setStatus("disabled");
    }
  }

  useEffect(() => {
    load();
  }, []);

  return (
    <div>
      <div className="flex items-start justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-700 dark:bg-slate-900/50">
        <div className="flex items-start gap-3">
          <div
            className={`flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-lg ${
              status === "enabled"
                ? "bg-green-100 dark:bg-green-900/30"
                : "bg-slate-200 dark:bg-slate-700"
            }`}
          >
            {status === "enabled" ? (
              <ShieldCheckIcon className="h-5 w-5 text-green-600 dark:text-green-400" />
            ) : (
              <ShieldOffIcon className="h-5 w-5 text-slate-500" />
            )}
          </div>
          <div>
            <p className="font-semibold text-slate-900 dark:text-white">
              Two-Factor Authentication
            </p>
            <p className="text-sm text-slate-500">
              {status === "loading" && "Loading..."}
              {status === "enabled" &&
                `Active. ${info?.backup_codes_remaining || 0} backup codes remaining.`}
              {status === "disabled" && "Add an extra layer of security with TOTP."}
            </p>
          </div>
        </div>

        {status === "disabled" && (
          <button
            onClick={() => setSetupOpen(true)}
            className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
          >
            Enable
          </button>
        )}
        {status === "enabled" && (
          <button
            onClick={() => setDisableOpen(true)}
            className="rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-100 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-400"
          >
            Disable
          </button>
        )}
      </div>

      {setupOpen && (
        <SetupModal
          onClose={() => setSetupOpen(false)}
          onSuccess={() => {
            setSetupOpen(false);
            load();
          }}
        />
      )}

      {disableOpen && (
        <DisableModal
          onClose={() => setDisableOpen(false)}
          onSuccess={() => {
            setDisableOpen(false);
            load();
          }}
        />
      )}
    </div>
  );
}

// ============================================================================
// Setup Modal (3 steps: QR → verify → backup codes)
// ============================================================================

type SetupStep = "qr" | "verify" | "backup";

function SetupModal({
  onClose,
  onSuccess,
}: {
  onClose: () => void;
  onSuccess: () => void;
}) {
  const [step, setStep] = useState<SetupStep>("qr");
  const [setupData, setSetupData] = useState<{
    qr_code: string;
    secret: string;
  } | null>(null);
  const [code, setCode] = useState("");
  const [loading, setLoading] = useState(true);
  const [enabling, setEnabling] = useState(false);
  const [backupCodes, setBackupCodes] = useState<string[]>([]);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [copiedCodes, setCopiedCodes] = useState(false);

  // Generate QR & secret saat modal open
  useEffect(() => {
    userApi
      .setup2FA()
      .then(setSetupData)
      .catch((err) => {
        toast.error(extractErrorMessage(err));
        onClose();
      })
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function handleVerify(e: FormEvent) {
    e.preventDefault();
    if (code.length !== 6) {
      toast.error("Enter the 6-digit code from your app");
      return;
    }
    setEnabling(true);
    try {
      const res = await userApi.enable2FA(code);
      setBackupCodes(res.backup_codes);
      setStep("backup");
      toast.success("2FA enabled!");
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setEnabling(false);
    }
  }

  async function copySecret() {
    if (!setupData) return;
    await navigator.clipboard.writeText(setupData.secret);
    setCopiedSecret(true);
    setTimeout(() => setCopiedSecret(false), 2000);
  }

  async function copyBackupCodes() {
    await navigator.clipboard.writeText(backupCodes.join("\n"));
    setCopiedCodes(true);
    setTimeout(() => setCopiedCodes(false), 2000);
  }

  return (
    <Modal
      open={true}
      onClose={step === "backup" ? onSuccess : onClose}
      title={
        step === "qr"
          ? "Setup 2FA — Step 1"
          : step === "verify"
          ? "Setup 2FA — Step 2"
          : "Save Your Backup Codes"
      }
      size="md"
    >
      {loading || !setupData ? (
        <div className="flex h-32 items-center justify-center">
          <Loader2Icon className="h-6 w-6 animate-spin text-blue-500" />
        </div>
      ) : step === "qr" ? (
        <div>
          <p className="mb-4 text-sm text-slate-600 dark:text-slate-300">
            Scan this QR code with your authenticator app (Google Authenticator,
            Authy, 1Password, etc.)
          </p>

          <div className="mb-4 flex justify-center rounded-xl bg-white p-4 dark:bg-slate-700">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={setupData.qr_code}
              alt="2FA QR Code"
              className="h-48 w-48"
            />
          </div>

          <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50 p-3 dark:border-slate-700 dark:bg-slate-900/50">
            <p className="mb-1 text-xs font-medium text-slate-500">
              Or enter manually:
            </p>
            <div className="flex items-center gap-2">
              <code className="flex-1 break-all font-mono text-xs text-slate-700 dark:text-slate-200">
                {setupData.secret}
              </code>
              <button
                onClick={copySecret}
                className="flex items-center gap-1 rounded-md bg-slate-200 px-2 py-1 text-xs hover:bg-slate-300 dark:bg-slate-700 dark:hover:bg-slate-600"
              >
                {copiedSecret ? (
                  <>
                    <CheckIcon className="h-3 w-3" /> Copied
                  </>
                ) : (
                  <>
                    <CopyIcon className="h-3 w-3" /> Copy
                  </>
                )}
              </button>
            </div>
          </div>

          <div className="flex justify-end gap-2">
            <button
              onClick={onClose}
              className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200"
            >
              Cancel
            </button>
            <button
              onClick={() => setStep("verify")}
              className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              Next
            </button>
          </div>
        </div>
      ) : step === "verify" ? (
        <form onSubmit={handleVerify}>
          <p className="mb-4 text-sm text-slate-600 dark:text-slate-300">
            Enter the 6-digit code from your authenticator app to confirm setup.
          </p>

          <input
            type="text"
            autoFocus
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={6}
            value={code}
            onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
            placeholder="000000"
            className="mb-5 block w-full rounded-lg border border-slate-300 bg-white px-4 py-3 text-center font-mono text-2xl tracking-widest text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />

          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setStep("qr")}
              className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200"
            >
              Back
            </button>
            <button
              type="submit"
              disabled={enabling || code.length !== 6}
              className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
            >
              {enabling && <Loader2Icon className="h-4 w-4 animate-spin" />}
              Verify & Enable
            </button>
          </div>
        </form>
      ) : (
        <div>
          <div className="mb-4 flex items-start gap-3 rounded-lg border border-amber-200 bg-amber-50 p-3 dark:border-amber-800/50 dark:bg-amber-900/20">
            <AlertTriangleIcon className="mt-0.5 h-5 w-5 flex-shrink-0 text-amber-600" />
            <div>
              <p className="text-sm font-semibold text-amber-800 dark:text-amber-300">
                Save these backup codes
              </p>
              <p className="mt-1 text-xs text-amber-700 dark:text-amber-400">
                Each code can be used once if you lose your device. Store them
                somewhere safe — they won&apos;t be shown again.
              </p>
            </div>
          </div>

          <div className="mb-4 grid grid-cols-2 gap-2 rounded-lg bg-slate-50 p-3 font-mono text-sm dark:bg-slate-900/50">
            {backupCodes.map((c) => (
              <code
                key={c}
                className="rounded bg-white px-2 py-1.5 text-center text-slate-700 dark:bg-slate-800 dark:text-slate-200"
              >
                {c}
              </code>
            ))}
          </div>

          <div className="flex justify-end gap-2">
            <button
              onClick={copyBackupCodes}
              className="flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200"
            >
              {copiedCodes ? (
                <>
                  <CheckIcon className="h-4 w-4" /> Copied
                </>
              ) : (
                <>
                  <CopyIcon className="h-4 w-4" /> Copy all
                </>
              )}
            </button>
            <button
              onClick={onSuccess}
              className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              I&apos;ve saved them
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}

// ============================================================================
// Disable Modal
// ============================================================================

function DisableModal({
  onClose,
  onSuccess,
}: {
  onClose: () => void;
  onSuccess: () => void;
}) {
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      await userApi.disable2FA(password);
      toast.success("2FA disabled");
      onSuccess();
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <Modal open={true} onClose={onClose} title="Disable 2FA" size="sm">
      <div className="mb-4 flex items-start gap-3 rounded-lg border border-red-200 bg-red-50 p-3 dark:border-red-800/50 dark:bg-red-900/20">
        <AlertTriangleIcon className="mt-0.5 h-5 w-5 flex-shrink-0 text-red-600" />
        <p className="text-sm text-red-700 dark:text-red-300">
          Disabling 2FA reduces account security. Confirm with your password.
        </p>
      </div>

      <form onSubmit={handleSubmit}>
        <label className="mb-1.5 block text-sm font-medium">Your Password</label>
        <input
          type="password"
          autoFocus
          required
          value={password}
          onChange={(e) => setPassword(e.target.value)}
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
            disabled={loading || !password}
            className="flex items-center gap-2 rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-60"
          >
            {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
            Disable 2FA
          </button>
        </div>
      </form>
    </Modal>
  );
}

// suppress unused imports
const _unused = { KeyIcon };
void _unused;
