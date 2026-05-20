"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/store/auth";
import { tokenStorage } from "@/lib/api/client";

/**
 * Guard untuk halaman authenticated.
 * Auto-fetch user info kalau ada token tapi tidak ada user di store.
 * Auto-redirect ke login kalau tidak authenticated.
 */
export function useAuthGuard(options?: { adminOnly?: boolean }) {
  const router = useRouter();
  const user = useAuthStore((s) => s.user);
  const fetchMe = useAuthStore((s) => s.fetchMe);
  const [hasCheckedToken, setHasCheckedToken] = useState(false);

  useEffect(() => {
    const token = tokenStorage.getAccess();

    // No token sama sekali → redirect
    if (!token) {
      router.replace("/login");
      return;
    }

    // Punya token tapi belum punya user di store → fetch
    // Hanya redirect kalau fetchMe gagal & sudah dicek
    if (!user && !hasCheckedToken) {
      setHasCheckedToken(true);
      fetchMe().catch(() => {
        // fetchMe sudah handle clear tokens kalau gagal
        router.replace("/login");
      });
      return;
    }

    // Admin-only check
    if (user && options?.adminOnly && user.role !== "admin") {
      router.replace("/files");
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user, options?.adminOnly]);

  return { user, isReady: !!user };
}
