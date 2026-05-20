"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api/client";

interface AuthImageProps {
  url: string; // relative path setelah /api/v1, e.g. "/files/{id}/thumbnail"
  alt: string;
  className?: string;
  fallback?: React.ReactNode;
}

/**
 * Image component yang fetch image via axios (dengan auth token)
 * lalu convert ke blob URL untuk display.
 *
 * Pakai ini untuk endpoint authenticated yang return image binary.
 */
export function AuthImage({ url, alt, className, fallback }: AuthImageProps) {
  const [src, setSrc] = useState<string | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    let cancelled = false;
    let blobUrl: string | null = null;

    setError(false);
    setSrc(null);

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
  }, [url]);

  if (error || !src) {
    return <>{fallback}</>;
  }

  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={src} alt={alt} className={className} loading="lazy" />
  );
}
