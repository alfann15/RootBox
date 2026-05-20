"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { tokenStorage } from "@/lib/api/client";

export default function HomePage() {
  const router = useRouter();

  useEffect(() => {
    if (tokenStorage.getAccess()) {
      router.replace("/files");
    } else {
      router.replace("/login");
    }
  }, [router]);

  return (
    <div className="flex min-h-screen items-center justify-center">
      <div className="text-gray-500">Loading...</div>
    </div>
  );
}
