"use client";

import { useEffect, useState } from "react";
import {
  XIcon,
  DownloadIcon,
  Loader2Icon,
  FileIcon as DefaultFileIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
} from "lucide-react";
import { api } from "@/lib/api/client";
import { fileApi } from "@/lib/api/files";
import { formatBytes } from "@/lib/utils";
import { FileTypeIcon } from "./file-icon";
import type { FileItem } from "@/types/api";

interface FilePreviewProps {
  file: FileItem | null;
  onClose: () => void;
  /** List file untuk navigation. Kalau diberi, tombol ← → muncul. */
  files?: FileItem[];
  onNavigate?: (file: FileItem) => void;
}

export function FilePreview({ file, onClose, files, onNavigate }: FilePreviewProps) {
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);

  // Compute prev/next file
  const currentIndex = files && file ? files.findIndex((f) => f.id === file.id) : -1;
  const prevFile = files && currentIndex > 0 ? files[currentIndex - 1] : null;
  const nextFile =
    files && currentIndex >= 0 && currentIndex < files.length - 1
      ? files[currentIndex + 1]
      : null;

  useEffect(() => {
    if (!file) {
      setPreviewUrl(null);
      setError(false);
      return;
    }

    const isPreviewable =
      isImage(file.mime_type) ||
      isVideo(file.mime_type) ||
      isAudio(file.mime_type) ||
      file.mime_type === "application/pdf" ||
      file.mime_type.startsWith("text/");
    if (!isPreviewable) {
      return;
    }

    let cancelled = false;
    let blobUrl: string | null = null;
    setLoading(true);
    setError(false);

    api
      .get(`/files/${file.id}/preview`, { responseType: "blob" })
      .then((resp) => {
        if (cancelled) return;
        blobUrl = URL.createObjectURL(resp.data);
        setPreviewUrl(blobUrl);
      })
      .catch(() => {
        if (!cancelled) setError(true);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
      if (blobUrl) URL.revokeObjectURL(blobUrl);
    };
  }, [file]);

  // Keyboard navigation
  useEffect(() => {
    if (!file) return;
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        onClose();
        return;
      }
      if (e.key === "ArrowLeft" && prevFile && onNavigate) {
        e.preventDefault();
        onNavigate(prevFile);
      }
      if (e.key === "ArrowRight" && nextFile && onNavigate) {
        e.preventDefault();
        onNavigate(nextFile);
      }
    };
    document.addEventListener("keydown", handler);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", handler);
      document.body.style.overflow = "";
    };
  }, [file, prevFile, nextFile, onNavigate, onClose]);

  if (!file) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex flex-col bg-black/90"
      onClick={onClose}
    >
      {/* Header */}
      <div
        className="flex items-center justify-between gap-4 border-b border-white/10 px-4 py-3 text-white"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium">{file.filename}</p>
          <p className="text-xs text-white/60">
            {formatBytes(file.size)} · {file.mime_type}
            {files && currentIndex >= 0 && (
              <span className="ml-2">
                · {currentIndex + 1} of {files.length}
              </span>
            )}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => fileApi.download(file.id, file.filename)}
            className="flex items-center gap-1.5 rounded-lg bg-white/10 px-3 py-1.5 text-sm hover:bg-white/20"
          >
            <DownloadIcon className="h-4 w-4" />
            Download
          </button>
          <button
            onClick={onClose}
            className="rounded-lg p-2 hover:bg-white/10"
            aria-label="Close"
          >
            <XIcon className="h-5 w-5" />
          </button>
        </div>
      </div>

      {/* Body with nav buttons */}
      <div
        className="relative flex flex-1 items-center justify-center overflow-auto p-4"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Prev button */}
        {prevFile && onNavigate && (
          <button
            onClick={() => onNavigate(prevFile)}
            className="absolute left-2 top-1/2 z-10 flex h-12 w-12 -translate-y-1/2 items-center justify-center rounded-full bg-black/50 text-white transition hover:bg-black/70"
            aria-label="Previous file"
          >
            <ChevronLeftIcon className="h-6 w-6" />
          </button>
        )}

        {/* Next button */}
        {nextFile && onNavigate && (
          <button
            onClick={() => onNavigate(nextFile)}
            className="absolute right-2 top-1/2 z-10 flex h-12 w-12 -translate-y-1/2 items-center justify-center rounded-full bg-black/50 text-white transition hover:bg-black/70"
            aria-label="Next file"
          >
            <ChevronRightIcon className="h-6 w-6" />
          </button>
        )}

        {loading && <Loader2Icon className="h-12 w-12 animate-spin text-white/60" />}

        {error && (
          <div className="text-center text-white/70">
            <DefaultFileIcon className="mx-auto h-16 w-16" />
            <p className="mt-3">Failed to load preview</p>
            <button
              onClick={() => fileApi.download(file.id, file.filename)}
              className="mt-3 rounded-lg bg-white/10 px-4 py-2 text-sm hover:bg-white/20"
            >
              Download instead
            </button>
          </div>
        )}

        {!loading && !error && previewUrl && (
          <PreviewContent file={file} url={previewUrl} />
        )}

        {!loading && !error && !previewUrl && (
          <div className="text-center text-white/70">
            <FileTypeIcon mime={file.mime_type} size={80} className="mx-auto" />
            <p className="mt-4 text-lg font-medium">{file.filename}</p>
            <p className="text-sm">Preview not available for this file type</p>
            <button
              onClick={() => fileApi.download(file.id, file.filename)}
              className="mt-4 inline-flex items-center gap-2 rounded-lg bg-white/10 px-4 py-2 text-sm hover:bg-white/20"
            >
              <DownloadIcon className="h-4 w-4" />
              Download
            </button>
          </div>
        )}
      </div>

      {/* Footer hint untuk keyboard nav */}
      {files && files.length > 1 && (
        <div className="pointer-events-none px-4 py-2 text-center text-xs text-white/50">
          <kbd className="rounded border border-white/20 bg-white/10 px-1 py-0.5">←</kbd>
          <span className="mx-1">prev</span>
          <kbd className="rounded border border-white/20 bg-white/10 px-1 py-0.5">→</kbd>
          <span className="mx-1">next</span>
          <kbd className="rounded border border-white/20 bg-white/10 px-1 py-0.5">Esc</kbd>
          <span className="mx-1">close</span>
        </div>
      )}
    </div>
  );
}

function PreviewContent({ file, url }: { file: FileItem; url: string }) {
  if (isImage(file.mime_type)) {
    // eslint-disable-next-line @next/next/no-img-element
    return (
      <img
        src={url}
        alt={file.filename}
        className="max-h-full max-w-full rounded-lg object-contain"
      />
    );
  }
  if (isVideo(file.mime_type)) {
    return (
      <video
        controls
        autoPlay
        src={url}
        className="max-h-full max-w-full rounded-lg"
      />
    );
  }
  if (isAudio(file.mime_type)) {
    return (
      <audio controls autoPlay src={url} className="w-full max-w-md" />
    );
  }
  if (file.mime_type === "application/pdf") {
    return (
      <iframe
        src={url}
        title={file.filename}
        className="h-full w-full rounded-lg bg-white"
      />
    );
  }
  // Text files
  return <TextPreview url={url} filename={file.filename} />;
}

function TextPreview({ url, filename }: { url: string; filename: string }) {
  const [text, setText] = useState<string>("");

  useEffect(() => {
    fetch(url)
      .then((r) => r.text())
      .then(setText)
      .catch(() => setText("Failed to load"));
  }, [url]);

  return (
    <pre className="max-h-full max-w-4xl overflow-auto rounded-lg bg-slate-900 p-4 text-sm text-slate-100">
      <div className="mb-2 border-b border-white/10 pb-2 text-xs text-white/60">
        {filename}
      </div>
      {text}
    </pre>
  );
}

function isImage(mime: string) {
  return mime.startsWith("image/");
}
function isVideo(mime: string) {
  return mime.startsWith("video/");
}
function isAudio(mime: string) {
  return mime.startsWith("audio/");
}
