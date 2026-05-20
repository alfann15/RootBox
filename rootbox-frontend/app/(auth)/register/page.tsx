"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { toast } from "sonner";
import {
  Loader2Icon,
  CheckCircle2Icon,
  UserIcon,
  AtSignIcon,
  MailIcon,
  LockIcon,
} from "lucide-react";
import { useAuthStore } from "@/store/auth";
import { extractErrorMessage } from "@/lib/api/client";

export default function RegisterPage() {
  const register = useAuthStore((s) => s.register);
  const isLoading = useAuthStore((s) => s.isLoading);

  const [form, setForm] = useState({
    username: "",
    email: "",
    full_name: "",
    password: "",
  });
  const [success, setSuccess] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    try {
      await register(form);
      setSuccess(true);
      toast.success("Registration successful! Please check your email.");
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  }

  if (success) {
    return (
      <div className="rounded-2xl border border-white/40 bg-white/80 p-8 text-center shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/80">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/30">
          <CheckCircle2Icon className="h-10 w-10 text-green-600 dark:text-green-400" />
        </div>
        <h2 className="mb-2 text-xl font-bold text-slate-900 dark:text-white">
          Check your email
        </h2>
        <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
          We&apos;ve sent a verification link to <strong>{form.email}</strong>.
          Click the link to activate your account.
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
        Create your account
      </h2>
      <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
        Get started with your personal cloud storage
      </p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <Field
          label="Full Name"
          icon={<UserIcon className="h-4 w-4" />}
          type="text"
          value={form.full_name}
          onChange={(v) => setForm({ ...form, full_name: v })}
          placeholder="John Doe"
          required
        />
        <Field
          label="Username"
          icon={<AtSignIcon className="h-4 w-4" />}
          type="text"
          value={form.username}
          onChange={(v) => setForm({ ...form, username: v.toLowerCase() })}
          placeholder="johndoe"
          hint="3-30 chars: a-z, 0-9, dot, underscore"
          required
        />
        <Field
          label="Email"
          icon={<MailIcon className="h-4 w-4" />}
          type="email"
          value={form.email}
          onChange={(v) => setForm({ ...form, email: v })}
          placeholder="john@example.com"
          required
        />
        <Field
          label="Password"
          icon={<LockIcon className="h-4 w-4" />}
          type="password"
          value={form.password}
          onChange={(v) => setForm({ ...form, password: v })}
          placeholder="••••••••"
          hint="Min 8 chars with letters and numbers"
          required
        />

        <button
          type="submit"
          disabled={isLoading}
          className="flex w-full items-center justify-center gap-2 rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 transition hover:from-sky-600 hover:to-blue-700 hover:shadow-blue-500/40 focus:ring-4 focus:ring-blue-500/30 disabled:opacity-60"
        >
          {isLoading && <Loader2Icon className="h-4 w-4 animate-spin" />}
          Create Account
        </button>

        <p className="text-center text-sm text-slate-500 dark:text-slate-400">
          Already have an account?{" "}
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

function Field({
  label,
  icon,
  type,
  value,
  onChange,
  placeholder,
  hint,
  required,
}: {
  label: string;
  icon?: React.ReactNode;
  type: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  hint?: string;
  required?: boolean;
}) {
  return (
    <div>
      <label className="mb-2 block text-sm font-medium text-slate-900 dark:text-white">
        {label}
      </label>
      <div className="relative">
        {icon && (
          <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400">
            {icon}
          </span>
        )}
        <input
          type={type}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          required={required}
          placeholder={placeholder}
          className={`block w-full rounded-lg border border-slate-300 bg-white py-2.5 ${
            icon ? "pl-10" : "pl-3"
          } pr-3 text-slate-900 transition focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white`}
        />
      </div>
      {hint && (
        <p className="mt-1.5 text-xs text-slate-500 dark:text-slate-400">{hint}</p>
      )}
    </div>
  );
}
