"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api/client";
import { cn } from "@/lib/utils";

interface UserAvatarProps {
  userId?: string;
  hasAvatar?: boolean;
  fullName: string;
  size?: number;
  className?: string;
  /** Bump key untuk force re-fetch setelah upload */
  cacheKey?: string | number;
}

/**
 * Avatar component yang fetch via auth, fallback ke initial letter dengan gradient bg.
 *
 * Pakai `userId="me"` untuk avatar sendiri (`/users/me/avatar`).
 * Pakai `userId="<uuid>"` untuk avatar user lain (`/users/:id/avatar`).
 */
export function UserAvatar({
  userId,
  hasAvatar,
  fullName,
  size = 40,
  className,
  cacheKey,
}: UserAvatarProps) {
  const [src, setSrc] = useState<string | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    if (!hasAvatar || !userId) {
      setSrc(null);
      setError(false);
      return;
    }

    let cancelled = false;
    let blobUrl: string | null = null;
    setError(false);
    setSrc(null);

    const url = userId === "me" ? "/users/me/avatar" : `/users/${userId}/avatar`;
    api
      .get(url, { responseType: "blob" })
      .then((resp) => {
        if (cancelled) return;
        blobUrl = URL.createObjectURL(resp.data);
        setSrc(blobUrl);
      })
      .catch(() => {
        if (!cancelled) setError(true);
      });

    return () => {
      cancelled = true;
      if (blobUrl) URL.revokeObjectURL(blobUrl);
    };
  }, [userId, hasAvatar, cacheKey]);

  const initial = fullName.charAt(0).toUpperCase() || "?";
  const fontSize = Math.floor(size * 0.4);

  if (src && !error) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={src}
        alt={fullName}
        className={cn("flex-shrink-0 rounded-full object-cover", className)}
        style={{ width: size, height: size }}
      />
    );
  }

  return (
    <div
      className={cn(
        "flex flex-shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-blue-600 font-semibold text-white shadow-sm",
        className
      )}
      style={{ width: size, height: size, fontSize }}
    >
      {initial}
    </div>
  );
}
