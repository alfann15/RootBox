"use client";

import { useRef, useState, type DragEvent } from "react";
import { toast } from "sonner";
import { UploadCloudIcon, Loader2Icon } from "lucide-react";
import { fileApi } from "@/lib/api/files";
import { extractErrorMessage } from "@/lib/api/client";
import { formatBytes } from "@/lib/utils";

interface UploadAreaProps {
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

export function UploadArea({ folderId, onUploaded }: UploadAreaProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragOver, setDragOver] = useState(false);
  const [uploads, setUploads] = useState<UploadingFile[]>([]);

  async function handleFiles(files: FileList | null) {
    if (!files || files.length === 0) return;

    const items: UploadingFile[] = Array.from(files).map((f) => ({
      name: f.name,
      size: f.size,
      progress: 0,
      status: "uploading",
    }));
    setUploads((prev) => [...prev, ...items]);
    const startIdx = uploads.length;

    let allOk = true;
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
          if (next[idx]) next[idx] = { ...next[idx], status: "done", progress: 100 };
          return next;
        });
      } catch (err) {
        allOk = false;
        const msg = extractErrorMessage(err);
        setUploads((prev) => {
          const next = [...prev];
          if (next[idx])
            next[idx] = { ...next[idx], status: "error", error: msg };
          return next;
        });
        toast.error(`Failed: ${file.name} - ${msg}`);
      }
    }

    onUploaded();
    if (allOk) toast.success(`${files.length} file(s) uploaded`);

    // Auto-clear setelah 3 detik
    setTimeout(() => setUploads([]), 3000);
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    setDragOver(false);
    handleFiles(e.dataTransfer.files);
  }

  return (
    <>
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
        className={`group relative flex cursor-pointer flex-col items-center justify-center gap-2 rounded-2xl border-2 border-dashed p-8 transition ${
          dragOver
            ? "border-blue-500 bg-blue-50 dark:bg-blue-900/20"
            : "border-slate-300 bg-slate-50 hover:border-blue-400 hover:bg-slate-100 dark:border-slate-600 dark:bg-slate-800/50 dark:hover:border-blue-500 dark:hover:bg-slate-800"
        }`}
      >
        <UploadCloudIcon className="h-10 w-10 text-slate-400 group-hover:text-blue-500" />
        <div className="text-center">
          <p className="text-sm font-medium text-slate-700 dark:text-slate-200">
            Drop files here or click to upload
          </p>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            Multiple files supported
          </p>
        </div>
      </div>

      {uploads.length > 0 && (
        <div className="mt-3 space-y-2">
          {uploads.map((u, i) => (
            <div
              key={i}
              className="rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-700 dark:bg-slate-800"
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
                <div className="flex-shrink-0 text-xs font-medium">
                  {u.status === "uploading" && (
                    <div className="flex items-center gap-1 text-blue-600">
                      <Loader2Icon className="h-3 w-3 animate-spin" />
                      {u.progress}%
                    </div>
                  )}
                  {u.status === "done" && (
                    <span className="text-green-600">Done</span>
                  )}
                  {u.status === "error" && (
                    <span className="text-red-600">Failed</span>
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
    </>
  );
}
