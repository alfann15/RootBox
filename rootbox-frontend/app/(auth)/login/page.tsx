"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Loader2Icon, MailIcon, LockIcon, ShieldCheckIcon, ArrowLeftIcon } from "lucide-react";
import { useAuthStore } from "@/store/auth";
import { extractErrorMessage } from "@/lib/api/client";

export default function LoginPage() {
  const router = useRouter();
  const login = useAuthStore((s) => s.login);
  const isLoading = useAuthStore((s) => s.isLoading);

  const [step, setStep] = useState<"credentials" | "2fa">("credentials");
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [totpCode, setTotpCode] = useState("");

  async function handleCredentialsSubmit(e: FormEvent) {
    e.preventDefault();
    try {
      const res = await login(identifier, password);
      if (res.requires2FA) {
        setStep("2fa");
        return;
      }
      toast.success("Welcome back!");
      // Pakai hard navigation untuk pastikan state fresh
      window.location.href = "/files";
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  }

  async function handle2FASubmit(e: FormEvent) {
    e.preventDefault();
    if (totpCode.length < 6) {
      toast.error("Enter a 6+ digit code");
      return;
    }
    try {
      const res = await login(identifier, password, totpCode);
      if (res.requires2FA) {
        toast.error("Invalid code");
        return;
      }
      toast.success("Welcome back!");
      window.location.href = "/files";
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  }

  function handleBack() {
    setStep("credentials");
    setTotpCode("");
  }

  if (step === "2fa") {
    return (
      <div className="rounded-2xl border border-white/40 bg-white/80 p-8 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/80">
        <div className="mb-4 flex justify-center">
          <div className="flex h-14 w-14 items-center justify-center rounded-full bg-blue-100 dark:bg-blue-900/30">
            <ShieldCheckIcon className="h-7 w-7 text-blue-600 dark:text-blue-400" />
          </div>
        </div>
        <h2 className="mb-1 text-center text-2xl font-bold text-slate-900 dark:text-white">
          Two-Factor Authentication
        </h2>
        <p className="mb-6 text-center text-sm text-slate-500 dark:text-slate-400">
          Enter the 6-digit code from your authenticator app, or a backup code.
        </p>

        <form onSubmit={handle2FASubmit} className="space-y-4">
          <input
            type="text"
            autoFocus
            inputMode="text"
            value={totpCode}
            onChange={(e) => setTotpCode(e.target.value.trim())}
            placeholder="000000 or backup-code"
            className="block w-full rounded-lg border border-slate-300 bg-white px-4 py-3 text-center font-mono text-xl tracking-widest text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
          />

          <button
            type="submit"
            disabled={isLoading || totpCode.length < 6}
            className="flex w-full items-center justify-center gap-2 rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 transition hover:from-sky-600 hover:to-blue-700 disabled:opacity-60"
          >
            {isLoading && <Loader2Icon className="h-4 w-4 animate-spin" />}
            Verify
          </button>

          <button
            type="button"
            onClick={handleBack}
            className="flex w-full items-center justify-center gap-1.5 text-sm font-medium text-slate-500 hover:text-slate-700 dark:hover:text-slate-200"
          >
            <ArrowLeftIcon className="h-4 w-4" />
            Back to login
          </button>
        </form>
      </div>
    );
  }

  return (
    <div className="rounded-2xl border border-white/40 bg-white/80 p-8 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/80">
      <h2 className="mb-1 text-2xl font-bold text-slate-900 dark:text-white">
        Welcome back
      </h2>
      <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
        Sign in to continue to your cloud storage
      </p>

      <form onSubmit={handleCredentialsSubmit} className="space-y-4">
        <div>
          <label className="mb-2 block text-sm font-medium text-slate-900 dark:text-white">
            Email or Username
          </label>
          <div className="relative">
            <MailIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              required
              autoComplete="username"
              className="block w-full rounded-lg border border-slate-300 bg-white py-2.5 pl-10 pr-3 text-slate-900 transition focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              placeholder="alice or alice@example.com"
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
            />
          </div>
        </div>

        <div>
          <div className="mb-2 flex items-center justify-between">
            <label className="block text-sm font-medium text-slate-900 dark:text-white">
              Password
            </label>
            <Link
              href="/forgot-password"
              className="text-xs font-medium text-blue-600 hover:underline dark:text-blue-400"
            >
              Forgot password?
            </Link>
          </div>
          <div className="relative">
            <LockIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="password"
              required
              autoComplete="current-password"
              className="block w-full rounded-lg border border-slate-300 bg-white py-2.5 pl-10 pr-3 text-slate-900 transition focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
        </div>

        <button
          type="submit"
          disabled={isLoading}
          className="flex w-full items-center justify-center gap-2 rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 transition hover:from-sky-600 hover:to-blue-700 hover:shadow-blue-500/40 focus:ring-4 focus:ring-blue-500/30 disabled:opacity-60"
        >
          {isLoading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Sign In
        </button>

        <p className="text-center text-sm text-slate-500 dark:text-slate-400">
          Don&apos;t have an account?{" "}
          <Link
            href="/register"
            className="font-medium text-blue-600 hover:underline dark:text-blue-400"
          >
            Create one
          </Link>
        </p>
      </form>
    </div>
  );
}
