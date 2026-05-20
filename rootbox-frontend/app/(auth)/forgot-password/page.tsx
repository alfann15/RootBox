"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Loader2Icon, MailIcon, AtSignIcon } from "lucide-react";
import { authApi } from "@/lib/api/auth";
import { extractErrorMessage } from "@/lib/api/client";

export default function ForgotPasswordPage() {
  const [identifier, setIdentifier] = useState("");
  const [loading, setLoading] = useState(false);
  const [sent, setSent] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      await authApi.forgotPassword(identifier);
      setSent(true);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  if (sent) {
    return (
      <div className="rounded-2xl border border-white/40 bg-white/80 p-8 text-center shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/80">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-blue-100 dark:bg-blue-900/30">
          <MailIcon className="h-10 w-10 text-blue-600 dark:text-blue-400" />
        </div>
        <h2 className="mb-2 text-xl font-bold text-slate-900 dark:text-white">
          Check your email
        </h2>
        <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
          If an account with that email or username exists, a password reset
          link has been sent. The link expires in 1 hour.
        </p>
        <Link
          href="/login"
          className="inline-block rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 hover:from-sky-600 hover:to-blue-700"
        >
          Back to Login
        </Link>
      </div>
    );
  }

  return (
    <div className="rounded-2xl border border-white/40 bg-white/80 p-8 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/80">
      <h2 className="mb-1 text-2xl font-bold text-slate-900 dark:text-white">
        Forgot password?
      </h2>
      <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
        Enter your email or username and we&apos;ll send you a reset link.
      </p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="mb-2 block text-sm font-medium text-slate-900 dark:text-white">
            Email or Username
          </label>
          <div className="relative">
            <AtSignIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              required
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
              className="block w-full rounded-lg border border-slate-300 bg-white py-2.5 pl-10 pr-3 text-slate-900 transition focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              placeholder="you@example.com"
            />
          </div>
        </div>

        <button
          type="submit"
          disabled={loading}
          className="flex w-full items-center justify-center gap-2 rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 transition hover:from-sky-600 hover:to-blue-700 disabled:opacity-60"
        >
          {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Send Reset Link
        </button>

        <p className="text-center text-sm text-slate-500 dark:text-slate-400">
          Remember your password?{" "}
          <Link
            href="/login"
            className="font-medium text-blue-600 hover:underline dark:text-blue-400"
          >
            Sign in
          </Link>
        </p>
      </form>
    </div>
  );
}
