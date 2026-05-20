"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Logo } from "@/components/ui/logo";
import { tokenStorage } from "@/lib/api/client";

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const [checked, setChecked] = useState(false);

  useEffect(() => {
    // Kalau sudah ada token, redirect ke /files
    if (tokenStorage.getAccess()) {
      router.replace("/files");
    } else {
      setChecked(true);
    }
  }, [router]);

  // Jangan render auth pages sebelum check selesai (avoid flash)
  if (!checked) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-sky-50 via-white to-blue-100 dark:from-slate-950 dark:via-slate-900 dark:to-blue-950">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-blue-500 border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="relative min-h-screen overflow-hidden bg-gradient-to-br from-sky-50 via-white to-blue-100 dark:from-slate-950 dark:via-slate-900 dark:to-blue-950">
      {/* Decorative background blobs */}
      <div className="pointer-events-none absolute inset-0 overflow-hidden">
        <div className="absolute -top-40 -right-40 h-96 w-96 rounded-full bg-sky-300/30 blur-3xl dark:bg-sky-500/10" />
        <div className="absolute -bottom-40 -left-40 h-96 w-96 rounded-full bg-blue-400/30 blur-3xl dark:bg-blue-700/10" />
      </div>

      <div className="relative flex min-h-screen flex-col items-center justify-center p-4">
        <div className="mb-8 flex flex-col items-center gap-3">
          <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-white p-2 shadow-lg ring-1 ring-slate-200 dark:bg-slate-800 dark:ring-slate-700">
            <Logo size={48} />
          </div>
          <h1 className="text-3xl font-bold text-slate-900 dark:text-white">
            RootBox
          </h1>
        </div>

        <div className="w-full max-w-md">{children}</div>

        <p className="mt-8 text-sm text-slate-500 dark:text-slate-400">
          Self-hosted cloud storage
        </p>
      </div>
    </div>
  );
}
