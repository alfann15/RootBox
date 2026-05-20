"use client";

import { Suspense, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { toast } from "sonner";
import { Loader2Icon, CheckCircle2Icon, AlertCircleIcon } from "lucide-react";
import { authApi } from "@/lib/api/auth";
import { extractErrorMessage } from "@/lib/api/client";

export default function ResetPasswordPage() {
  return (
    <Suspense fallback={<LoadingFallback />}>
      <ResetPasswordForm />
    </Suspense>
  );
}

function LoadingFallback() {
  return (
    <div className="rounded-2xl bg-white p-8 text-center shadow-xl dark:bg-gray-800">
      <Loader2Icon className="mx-auto h-8 w-8 animate-spin text-blue-500" />
    </div>
  );
}

function ResetPasswordForm() {
  const router = useRouter();
  const params = useSearchParams();
  const token = params.get("token") || "";

  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);
  const [done, setDone] = useState(false);

  if (!token) {
    return (
      <div className="rounded-2xl bg-white p-8 text-center shadow-xl dark:bg-gray-800">
        <AlertCircleIcon className="mx-auto mb-4 h-12 w-12 text-red-500" />
        <h2 className="mb-2 text-xl font-bold text-gray-900 dark:text-white">
          Invalid reset link
        </h2>
        <p className="mb-6 text-sm text-gray-500 dark:text-gray-400">
          The reset link is missing the token. Please request a new one.
        </p>
        <Link
          href="/forgot-password"
          className="inline-block rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-blue-700"
        >
          Request new link
        </Link>
      </div>
    );
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (password !== confirm) {
      toast.error("Passwords do not match");
      return;
    }
    setLoading(true);
    try {
      await authApi.resetPassword(token, password);
      setDone(true);
      toast.success("Password reset successful");
      setTimeout(() => router.push("/login"), 2000);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  if (done) {
    return (
      <div className="rounded-2xl bg-white p-8 text-center shadow-xl dark:bg-gray-800">
        <CheckCircle2Icon className="mx-auto mb-4 h-12 w-12 text-green-500" />
        <h2 className="mb-2 text-xl font-bold text-gray-900 dark:text-white">
          Password reset!
        </h2>
        <p className="mb-6 text-sm text-gray-500 dark:text-gray-400">
          You will be redirected to login in a moment...
        </p>
      </div>
    );
  }

  return (
    <div className="rounded-2xl bg-white p-8 shadow-xl dark:bg-gray-800">
      <h2 className="mb-6 text-2xl font-bold text-gray-900 dark:text-white">
        Reset your password
      </h2>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="mb-2 block text-sm font-medium">New Password</label>
          <input
            type="password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="block w-full rounded-lg border border-gray-300 bg-gray-50 p-2.5 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            placeholder="••••••••"
          />
          <p className="mt-1 text-xs text-gray-500">
            Min 8 chars with letters and numbers
          </p>
        </div>

        <div>
          <label className="mb-2 block text-sm font-medium">
            Confirm Password
          </label>
          <input
            type="password"
            required
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
            className="block w-full rounded-lg border border-gray-300 bg-gray-50 p-2.5 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            placeholder="••••••••"
          />
        </div>

        <button
          type="submit"
          disabled={loading}
          className="flex w-full items-center justify-center gap-2 rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
        >
          {loading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Reset Password
        </button>
      </form>
    </div>
  );
}
