"use client";

import { useRef, useState, type DragEvent } from "react";
import { toast } from "sonner";
import { UploadCloudIcon, Loader2Icon, CheckIcon, XIcon } from "lucide-react";
import { Modal } from "@/components/ui/modal";
import { fileApi } from "@/lib/api/files";
import { extractErrorMessage } from "@/lib/api/client";
import { formatBytes } from "@/lib/utils";

interface UploadModalProps {
  open: boolean;
  onClose: () => void;
  folderId: string | null;
  onUploaded: () => void;
}

interface UploadingFile {
  name: string;
  size: number;
  progress: number;
  status: "uploading" | "done" | "error";
  error?: string;
}

export function UploadModal({
  open,
  onClose,
  folderId,
  onUploaded,
}: UploadModalProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragOver, setDragOver] = useState(false);
  const [uploads, setUploads] = useState<UploadingFile[]>([]);
  const [uploading, setUploading] = useState(false);

  function handleClose() {
    if (uploading) return;
    setUploads([]);
    onClose();
  }

  async function handleFiles(files: FileList | null) {
    if (!files || files.length === 0) return;

    const items: UploadingFile[] = Array.from(files).map((f) => ({
      name: f.name,
      size: f.size,
      progress: 0,
      status: "uploading",
    }));
    const startIdx = uploads.length;
    setUploads((prev) => [...prev, ...items]);
    setUploading(true);

    let successCount = 0;
    for (let i = 0; i < files.length; i++) {
      const file = files[i];
      const idx = startIdx + i;
      try {
        await fileApi.upload(file, folderId, (pct) => {
          setUploads((prev) => {
            const next = [...prev];
            if (next[idx]) next[idx] = { ...next[idx], progress: pct };
            return next;
          });
        });
        setUploads((prev) => {
          const next = [...prev];
          if (next[idx])
            next[idx] = { ...next[idx], status: "done", progress: 100 };
          return next;
        });
        successCount++;
      } catch (err) {
        const msg = extractErrorMessage(err);
        setUploads((prev) => {
          const next = [...prev];
          if (next[idx])
            next[idx] = { ...next[idx], status: "error", error: msg };
          return next;
        });
      }
    }

    setUploading(false);
    onUploaded();

    if (successCount > 0) {
      toast.success(`${successCount} file(s) uploaded successfully`);
    }
    if (successCount < files.length) {
      toast.error(`${files.length - successCount} file(s) failed`);
    }
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    setDragOver(false);
    handleFiles(e.dataTransfer.files);
  }

  return (
    <Modal open={open} onClose={handleClose} title="Upload Files" size="lg">
      <input
        ref={inputRef}
        type="file"
        multiple
        className="hidden"
        onChange={(e) => handleFiles(e.target.files)}
      />

      <div
        onDragOver={(e) => {
          e.preventDefault();
          setDragOver(true);
        }}
        onDragLeave={() => setDragOver(false)}
        onDrop={handleDrop}
        onClick={() => inputRef.current?.click()}
        className={`group flex cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed p-8 transition ${
          dragOver
            ? "border-blue-500 bg-blue-50 dark:bg-blue-900/20"
            : "border-slate-300 bg-slate-50 hover:border-blue-400 hover:bg-slate-100 dark:border-slate-600 dark:bg-slate-800/50 dark:hover:border-blue-500"
        }`}
      >
        <UploadCloudIcon className="h-12 w-12 text-slate-400 group-hover:text-blue-500" />
        <div className="text-center">
          <p className="text-sm font-medium text-slate-700 dark:text-slate-200">
            Drop files here or click to browse
          </p>
          <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
            Multiple files supported
          </p>
        </div>
      </div>

      {uploads.length > 0 && (
        <div className="mt-4 max-h-72 space-y-2 overflow-y-auto">
          {uploads.map((u, i) => (
            <div
              key={i}
              className="rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-700 dark:bg-slate-800/50"
            >
              <div className="flex items-center justify-between gap-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium text-slate-900 dark:text-white">
                    {u.name}
                  </p>
                  <p className="text-xs text-slate-500">
                    {formatBytes(u.size)}
                    {u.status === "error" && (
                      <span className="ml-2 text-red-500">{u.error}</span>
                    )}
                  </p>
                </div>
                <div className="flex-shrink-0">
                  {u.status === "uploading" && (
                    <span className="flex items-center gap-1 text-xs font-medium text-blue-600">
                      <Loader2Icon className="h-3.5 w-3.5 animate-spin" />
                      {u.progress}%
                    </span>
                  )}
                  {u.status === "done" && (
                    <span className="flex h-6 w-6 items-center justify-center rounded-full bg-green-100 text-green-600 dark:bg-green-900/30 dark:text-green-400">
                      <CheckIcon className="h-3.5 w-3.5" strokeWidth={3} />
                    </span>
                  )}
                  {u.status === "error" && (
                    <span className="flex h-6 w-6 items-center justify-center rounded-full bg-red-100 text-red-600 dark:bg-red-900/30 dark:text-red-400">
                      <XIcon className="h-3.5 w-3.5" strokeWidth={3} />
                    </span>
                  )}
                </div>
              </div>
              <div className="mt-2 h-1 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
                <div
                  className={`h-full transition-all ${
                    u.status === "error"
                      ? "bg-red-500"
                      : u.status === "done"
                      ? "bg-green-500"
                      : "bg-blue-500"
                  }`}
                  style={{ width: `${u.progress}%` }}
                />
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="mt-5 flex justify-end gap-2">
        <button
          onClick={handleClose}
          disabled={uploading}
          className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600"
        >
          {uploading ? "Uploading..." : uploads.length > 0 ? "Done" : "Close"}
        </button>
      </div>
    </Modal>
  );
}
