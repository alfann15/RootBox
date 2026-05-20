"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useParams } from "next/navigation";
import {
  DownloadIcon,
  Loader2Icon,
  LockIcon,
  AlertCircleIcon,
  CloudOffIcon,
  EyeIcon,
  ChevronRightIcon,
  HomeIcon,
  ArrowLeftIcon,
} from "lucide-react";
import axios from "axios";
import { Logo } from "@/components/ui/logo";
import { FileTypeIcon, FolderTypeIcon } from "@/components/files/file-icon";
import { formatBytes, formatDate, formatRelativeTime, truncate } from "@/lib/utils";

const API_URL =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

// API response shape
interface BaseShareInfo {
  type: "file" | "folder";
  permission: string;
  requires_password: boolean;
  is_public: boolean;
  expires_at?: string;
  view_count: number;
  shared_by: string;
}

interface FileShareInfo extends BaseShareInfo {
  type: "file";
  file: {
    id: string;
    filename: string;
    size: number;
    mime_type: string;
    has_thumbnail: boolean;
  };
}

interface FolderContents {
  subfolders: { id: string; name: string; files_count: number; subfolders_count: number }[];
  files: {
    id: string;
    filename: string;
    size: number;
    mime_type: string;
    has_thumbnail: boolean;
    created_at: string;
  }[];
}

interface FolderShareInfo extends BaseShareInfo {
  type: "folder";
  folder: { id: string; name: string };
  contents: FolderContents;
}

type ShareInfo = FileShareInfo | FolderShareInfo;

export default function PublicSharePage() {
  const params = useParams();
  const token = params.token as string;

  const [info, setInfo] = useState<ShareInfo | null>(null);
  const [loading, setLoading] = useState(true);
  const [errorCode, setErrorCode] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState("");
  const [password, setPassword] = useState("");

  // Untuk folder share: tracking folder yg sedang dibuka
  const [currentFolder, setCurrentFolder] = useState<{ id: string; name: string } | null>(null);
  const [currentContents, setCurrentContents] = useState<FolderContents | null>(null);
  const [folderLoading, setFolderLoading] = useState(false);
  const [breadcrumb, setBreadcrumb] = useState<{ id: string; name: string }[]>([]);

  // File preview modal (untuk folder share)
  const [previewFile, setPreviewFile] = useState<FolderContents["files"][0] | null>(null);

  async function loadInfo(pwd?: string) {
    setLoading(true);
    setErrorCode(null);
    try {
      const url = `${API_URL}/s/${token}${pwd ? `?password=${encodeURIComponent(pwd)}` : ""}`;
      const resp = await axios.get(url);
      const data = resp.data.data as ShareInfo;
      setInfo(data);
      if (data.type === "folder") {
        setCurrentFolder(data.folder);
        setCurrentContents(data.contents);
        setBreadcrumb([data.folder]);
      }
    } catch (err) {
      const data = axios.isAxiosError(err) ? err.response?.data : null;
      const code = data?.error?.code as string | undefined;
      const message = data?.message as string | undefined;
      setErrorCode(code || "ERROR");
      setErrorMessage(message || "Failed to load share");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadInfo();
  }, [token]);

  function handlePasswordSubmit(e: FormEvent) {
    e.preventDefault();
    loadInfo(password);
  }

  // Navigate ke subfolder
  async function navigateToFolder(folder: { id: string; name: string }, isBreadcrumb: boolean) {
    setFolderLoading(true);
    try {
      const url = `${API_URL}/s/${token}/folder/${folder.id}${
        password ? `?password=${encodeURIComponent(password)}` : ""
      }`;
      const resp = await axios.get(url);
      const data = resp.data.data;
      setCurrentFolder(folder);
      setCurrentContents(data.contents);

      if (isBreadcrumb) {
        // Trim breadcrumb sampai folder ini
        const idx = breadcrumb.findIndex((b) => b.id === folder.id);
        if (idx >= 0) setBreadcrumb(breadcrumb.slice(0, idx + 1));
      } else {
        setBreadcrumb([...breadcrumb, folder]);
      }
    } catch (err) {
      console.error(err);
    } finally {
      setFolderLoading(false);
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-sky-50 via-white to-blue-100 dark:from-slate-950 dark:via-slate-900 dark:to-blue-950">
      <header className="border-b border-slate-200/60 bg-white/60 backdrop-blur-md dark:border-slate-700/60 dark:bg-slate-900/60">
        <div className="mx-auto flex max-w-5xl items-center gap-3 px-4 py-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-white p-1 shadow-sm ring-1 ring-slate-200 dark:bg-slate-800 dark:ring-slate-700">
            <Logo size={28} />
          </div>
          <span className="text-lg font-bold text-slate-900 dark:text-white">RootBox</span>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4 py-8">
        {loading ? (
          <CenterCard>
            <Loader2Icon className="mx-auto h-10 w-10 animate-spin text-blue-500" />
            <p className="mt-3 text-slate-500">Loading share...</p>
          </CenterCard>
        ) : errorCode === "PASSWORD_REQUIRED" || errorCode === "INVALID_PASSWORD" ? (
          <PasswordPrompt
            password={password}
            onPasswordChange={setPassword}
            onSubmit={handlePasswordSubmit}
            invalid={errorCode === "INVALID_PASSWORD"}
          />
        ) : errorCode ? (
          <ErrorView code={errorCode} message={errorMessage} />
        ) : info?.type === "file" ? (
          <FileShareView token={token} password={password} info={info} />
        ) : info?.type === "folder" ? (
          <FolderShareView
            token={token}
            password={password}
            info={info}
            breadcrumb={breadcrumb}
            currentContents={currentContents}
            folderLoading={folderLoading}
            onNavigateBreadcrumb={(f) => navigateToFolder(f, true)}
            onNavigateSubfolder={(f) => navigateToFolder(f, false)}
            onPreviewFile={setPreviewFile}
          />
        ) : null}
      </main>

      {/* File preview overlay untuk folder share */}
      {previewFile && info?.type === "folder" && (
        <FilePreviewOverlay
          token={token}
          password={password}
          file={previewFile}
          permission={info.permission}
          onClose={() => setPreviewFile(null)}
        />
      )}
    </div>
  );
}

// ============================================================================
// Sub-components
// ============================================================================

function CenterCard({ children }: { children: React.ReactNode }) {
  return (
    <div className="mx-auto max-w-md rounded-2xl border border-white/60 bg-white/80 p-8 text-center shadow-xl backdrop-blur-sm dark:border-slate-700/60 dark:bg-slate-800/80">
      {children}
    </div>
  );
}

function PasswordPrompt({
  password,
  onPasswordChange,
  onSubmit,
  invalid,
}: {
  password: string;
  onPasswordChange: (v: string) => void;
  onSubmit: (e: FormEvent) => void;
  invalid: boolean;
}) {
  return (
    <CenterCard>
      <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-amber-100 dark:bg-amber-900/30">
        <LockIcon className="h-7 w-7 text-amber-600 dark:text-amber-400" />
      </div>
      <h2 className="mb-1 text-xl font-bold text-slate-900 dark:text-white">Password required</h2>
      <p className="mb-5 text-sm text-slate-500">This shared item is password-protected.</p>
      <form onSubmit={onSubmit} className="space-y-3">
        <input
          type="password"
          autoFocus
          value={password}
          onChange={(e) => onPasswordChange(e.target.value)}
          placeholder="Enter password"
          className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        />
        {invalid && <p className="text-sm text-red-600">Incorrect password</p>}
        <button
          type="submit"
          disabled={!password}
          className="w-full rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700 disabled:opacity-60"
        >
          Unlock
        </button>
      </form>
    </CenterCard>
  );
}

function ErrorView({ code, message }: { code: string; message: string }) {
  const config = {
    SHARE_EXPIRED: { title: "Link expired", icon: <CloudOffIcon className="h-7 w-7 text-red-600 dark:text-red-400" /> },
    SHARE_REVOKED: { title: "Link revoked", icon: <CloudOffIcon className="h-7 w-7 text-red-600 dark:text-red-400" /> },
    NOT_FOUND: { title: "Link not found", icon: <AlertCircleIcon className="h-7 w-7 text-red-600 dark:text-red-400" /> },
  }[code as "SHARE_EXPIRED" | "SHARE_REVOKED" | "NOT_FOUND"] || {
    title: "Unable to access share",
    icon: <AlertCircleIcon className="h-7 w-7 text-red-600 dark:text-red-400" />,
  };

  return (
    <CenterCard>
      <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/30">
        {config.icon}
      </div>
      <h2 className="mb-1 text-xl font-bold text-slate-900 dark:text-white">{config.title}</h2>
      <p className="text-sm text-slate-500">{message}</p>
    </CenterCard>
  );
}

// ============================================================================
// File Share View (single file)
// ============================================================================

function FileShareView({
  token,
  password,
  info,
}: {
  token: string;
  password: string;
  info: FileShareInfo;
}) {
  const [previewBlobUrl, setPreviewBlobUrl] = useState<string | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [downloading, setDownloading] = useState(false);

  const canDownload = info.permission === "download" || info.permission === "edit";
  const previewable = isPreviewable(info.file.mime_type);

  useEffect(() => {
    if (!previewable) return;
    let cancelled = false;
    let blobUrl: string | null = null;
    setPreviewLoading(true);

    const url = `${API_URL}/s/${token}/preview${
      password ? `?password=${encodeURIComponent(password)}` : ""
    }`;

    axios
      .get(url, { responseType: "blob" })
      .then((resp) => {
        if (cancelled) return;
        blobUrl = URL.createObjectURL(resp.data);
        setPreviewBlobUrl(blobUrl);
      })
      .catch(() => {})
      .finally(() => {
        if (!cancelled) setPreviewLoading(false);
      });

    return () => {
      cancelled = true;
      if (blobUrl) URL.revokeObjectURL(blobUrl);
    };
  }, [token, password, previewable]);

  async function handleDownload() {
    setDownloading(true);
    try {
      const url = `${API_URL}/s/${token}/download${
        password ? `?password=${encodeURIComponent(password)}` : ""
      }`;
      const resp = await axios.get(url, { responseType: "blob" });
      const blobUrl = URL.createObjectURL(resp.data);
      const a = document.createElement("a");
      a.href = blobUrl;
      a.download = info.file.filename;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(blobUrl);
    } finally {
      setDownloading(false);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/60 bg-white/80 p-4 shadow-sm backdrop-blur-sm dark:border-slate-700/60 dark:bg-slate-800/80">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-slate-100 dark:bg-slate-700">
            <FileTypeIcon mime={info.file.mime_type} size={28} />
          </div>
          <div className="min-w-0">
            <h2 className="truncate text-lg font-bold text-slate-900 dark:text-white">
              {info.file.filename}
            </h2>
            <p className="text-xs text-slate-500">
              {formatBytes(info.file.size)} · Shared by {info.shared_by}
              {info.expires_at && ` · Expires ${formatDate(info.expires_at)}`}
            </p>
          </div>
        </div>
        {canDownload ? (
          <button
            onClick={handleDownload}
            disabled={downloading}
            className="flex items-center gap-2 rounded-lg bg-gradient-to-r from-sky-500 to-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 hover:from-sky-600 hover:to-blue-700 disabled:opacity-60"
          >
            {downloading ? <Loader2Icon className="h-4 w-4 animate-spin" /> : <DownloadIcon className="h-4 w-4" />}
            Download
          </button>
        ) : (
          <span className="flex items-center gap-1.5 rounded-lg bg-slate-100 px-3 py-2 text-sm font-medium text-slate-600 dark:bg-slate-700 dark:text-slate-300">
            <EyeIcon className="h-4 w-4" />
            View only
          </span>
        )}
      </div>

      <div className="overflow-hidden rounded-2xl border border-white/60 bg-white/80 shadow-sm backdrop-blur-sm dark:border-slate-700/60 dark:bg-slate-800/80">
        {!previewable ? (
          <div className="flex flex-col items-center justify-center px-6 py-16 text-center">
            <FileTypeIcon mime={info.file.mime_type} size={80} />
            <p className="mt-4 text-base font-medium text-slate-700 dark:text-slate-200">
              Preview not available
            </p>
            <p className="text-sm text-slate-500">
              {canDownload ? "Use the Download button above to save the file." : "This file type cannot be previewed in browser."}
            </p>
          </div>
        ) : previewLoading ? (
          <div className="flex items-center justify-center px-6 py-24">
            <Loader2Icon className="h-10 w-10 animate-spin text-blue-500" />
          </div>
        ) : previewBlobUrl ? (
          <PreviewContent mime={info.file.mime_type} url={previewBlobUrl} filename={info.file.filename} />
        ) : (
          <div className="flex flex-col items-center justify-center px-6 py-16 text-center">
            <AlertCircleIcon className="h-12 w-12 text-slate-300" />
            <p className="mt-3 text-sm text-slate-500">Failed to load preview</p>
          </div>
        )}
      </div>
    </div>
  );
}

// ============================================================================
// Folder Share View (browse folder contents)
// ============================================================================

function FolderShareView({
  password,
  token,
  info,
  breadcrumb,
  currentContents,
  folderLoading,
  onNavigateBreadcrumb,
  onNavigateSubfolder,
  onPreviewFile,
}: {
  token: string;
  password: string;
  info: FolderShareInfo;
  breadcrumb: { id: string; name: string }[];
  currentContents: FolderContents | null;
  folderLoading: boolean;
  onNavigateBreadcrumb: (f: { id: string; name: string }) => void;
  onNavigateSubfolder: (f: { id: string; name: string }) => void;
  onPreviewFile: (f: FolderContents["files"][0]) => void;
}) {
  const canDownload = info.permission === "download" || info.permission === "edit";

  return (
    <div className="space-y-4">
      <div className="rounded-2xl border border-white/60 bg-white/80 p-4 shadow-sm backdrop-blur-sm dark:border-slate-700/60 dark:bg-slate-800/80">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex min-w-0 items-center gap-3">
            <div className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-amber-100 dark:bg-amber-900/30">
              <FolderTypeIcon size={28} />
            </div>
            <div className="min-w-0">
              <h2 className="truncate text-lg font-bold text-slate-900 dark:text-white">
                {info.folder.name}
              </h2>
              <p className="text-xs text-slate-500">
                Folder · Shared by {info.shared_by}
                {info.expires_at && ` · Expires ${formatDate(info.expires_at)}`}
              </p>
            </div>
          </div>
          {!canDownload && (
            <span className="flex items-center gap-1.5 rounded-lg bg-slate-100 px-3 py-2 text-sm font-medium text-slate-600 dark:bg-slate-700 dark:text-slate-300">
              <EyeIcon className="h-4 w-4" />
              View only
            </span>
          )}
        </div>

        {/* Breadcrumb */}
        <nav className="mt-3 flex flex-wrap items-center gap-1 text-sm">
          {breadcrumb.map((b, idx) => {
            const isLast = idx === breadcrumb.length - 1;
            return (
              <div key={b.id} className="flex items-center gap-1">
                {idx > 0 && <ChevronRightIcon className="h-4 w-4 text-slate-400" />}
                {isLast ? (
                  <span className="font-semibold text-slate-900 dark:text-white">
                    {idx === 0 ? <HomeIcon className="inline h-4 w-4 -mt-0.5" /> : b.name}
                  </span>
                ) : (
                  <button
                    onClick={() => onNavigateBreadcrumb(b)}
                    className="rounded px-2 py-1 text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700 dark:hover:text-white"
                  >
                    {idx === 0 ? <HomeIcon className="inline h-4 w-4 -mt-0.5" /> : b.name}
                  </button>
                )}
              </div>
            );
          })}
        </nav>
      </div>

      {/* Contents */}
      <div className="rounded-2xl border border-white/60 bg-white/80 p-4 shadow-sm backdrop-blur-sm dark:border-slate-700/60 dark:bg-slate-800/80">
        {folderLoading ? (
          <div className="flex items-center justify-center py-16">
            <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
          </div>
        ) : !currentContents ||
          (currentContents.subfolders.length === 0 && currentContents.files.length === 0) ? (
          <div className="flex flex-col items-center py-16 text-center">
            <FolderTypeIcon size={48} />
            <p className="mt-3 text-slate-500">This folder is empty</p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {currentContents.subfolders.map((sf) => (
              <button
                key={sf.id}
                onDoubleClick={() => onNavigateSubfolder(sf)}
                onClick={() => onNavigateSubfolder(sf)}
                className="flex flex-col rounded-xl border border-slate-200 bg-white p-3 transition hover:border-blue-300 hover:shadow-md dark:border-slate-700 dark:bg-slate-800 dark:hover:border-blue-700"
              >
                <div className="flex aspect-square items-center justify-center rounded-lg bg-amber-50 dark:bg-amber-500/10">
                  <FolderTypeIcon size={64} />
                </div>
                <div className="mt-2 min-w-0 text-center">
                  <p className="truncate text-sm font-medium text-slate-900 dark:text-white">
                    {truncate(sf.name, 20)}
                  </p>
                  <p className="text-xs text-slate-500">
                    {(sf.files_count || 0) + (sf.subfolders_count || 0)} items
                  </p>
                </div>
              </button>
            ))}
            {currentContents.files.map((file) => (
              <button
                key={file.id}
                onClick={() => onPreviewFile(file)}
                className="flex flex-col rounded-xl border border-slate-200 bg-white p-3 transition hover:border-blue-300 hover:shadow-md dark:border-slate-700 dark:bg-slate-800 dark:hover:border-blue-700"
              >
                <div className="flex aspect-square items-center justify-center overflow-hidden rounded-lg bg-slate-100 dark:bg-slate-700/50">
                  {file.has_thumbnail ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img
                      src={`${API_URL}/s/${token}/thumbnail/${file.id}${
                        password ? `?password=${encodeURIComponent(password)}` : ""
                      }`}
                      alt={file.filename}
                      className="h-full w-full object-cover"
                    />
                  ) : (
                    <FileTypeIcon mime={file.mime_type} size={48} />
                  )}
                </div>
                <div className="mt-2 min-w-0">
                  <p className="truncate text-left text-sm font-medium text-slate-900 dark:text-white">
                    {file.filename}
                  </p>
                  <p className="text-left text-xs text-slate-500">
                    {formatBytes(file.size)} · {formatRelativeTime(file.created_at)}
                  </p>
                </div>
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

// ============================================================================
// File Preview Overlay (untuk folder share file)
// ============================================================================

function FilePreviewOverlay({
  token,
  password,
  file,
  permission,
  onClose,
}: {
  token: string;
  password: string;
  file: { id: string; filename: string; size: number; mime_type: string };
  permission: string;
  onClose: () => void;
}) {
  const [blobUrl, setBlobUrl] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const canDownload = permission === "download" || permission === "edit";
  const previewable = isPreviewable(file.mime_type);

  useEffect(() => {
    if (!previewable) {
      setLoading(false);
      return;
    }
    let cancelled = false;
    let url: string | null = null;
    setLoading(true);

    const previewUrl = `${API_URL}/s/${token}/preview?file_id=${file.id}${
      password ? `&password=${encodeURIComponent(password)}` : ""
    }`;
    axios
      .get(previewUrl, { responseType: "blob" })
      .then((resp) => {
        if (cancelled) return;
        url = URL.createObjectURL(resp.data);
        setBlobUrl(url);
      })
      .catch(() => {})
      .finally(() => !cancelled && setLoading(false));

    return () => {
      cancelled = true;
      if (url) URL.revokeObjectURL(url);
    };
  }, [token, password, file.id, previewable]);

  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", h);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", h);
      document.body.style.overflow = "";
    };
  }, [onClose]);

  async function handleDownload() {
    const url = `${API_URL}/s/${token}/download?file_id=${file.id}${
      password ? `&password=${encodeURIComponent(password)}` : ""
    }`;
    const resp = await axios.get(url, { responseType: "blob" });
    const blobDownloadUrl = URL.createObjectURL(resp.data);
    const a = document.createElement("a");
    a.href = blobDownloadUrl;
    a.download = file.filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(blobDownloadUrl);
  }

  return (
    <div
      className="fixed inset-0 z-50 flex flex-col bg-black/90"
      onClick={onClose}
    >
      <div
        className="flex items-center justify-between gap-4 border-b border-white/10 px-4 py-3 text-white"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex min-w-0 items-center gap-2">
          <button
            onClick={onClose}
            className="rounded-lg p-2 hover:bg-white/10"
            aria-label="Back"
          >
            <ArrowLeftIcon className="h-5 w-5" />
          </button>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium">{file.filename}</p>
            <p className="text-xs text-white/60">{formatBytes(file.size)}</p>
          </div>
        </div>
        {canDownload && (
          <button
            onClick={handleDownload}
            className="flex items-center gap-1.5 rounded-lg bg-white/10 px-3 py-1.5 text-sm hover:bg-white/20"
          >
            <DownloadIcon className="h-4 w-4" />
            Download
          </button>
        )}
      </div>

      <div className="flex flex-1 items-center justify-center overflow-auto p-4" onClick={(e) => e.stopPropagation()}>
        {loading ? (
          <Loader2Icon className="h-10 w-10 animate-spin text-white/60" />
        ) : !previewable || !blobUrl ? (
          <div className="text-center text-white/70">
            <FileTypeIcon mime={file.mime_type} size={80} className="mx-auto" />
            <p className="mt-3 text-lg font-medium">{file.filename}</p>
            <p className="text-sm">Preview not available</p>
          </div>
        ) : (
          <PreviewContent mime={file.mime_type} url={blobUrl} filename={file.filename} />
        )}
      </div>
    </div>
  );
}

// ============================================================================
// Helpers
// ============================================================================

function PreviewContent({ mime, url, filename }: { mime: string; url: string; filename: string }) {
  if (mime.startsWith("image/")) {
    return (
      <div className="flex items-center justify-center bg-slate-100 p-4 dark:bg-slate-900">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={url} alt={filename} className="max-h-[70vh] max-w-full rounded-lg object-contain" />
      </div>
    );
  }
  if (mime.startsWith("video/")) {
    return <video controls src={url} className="block max-h-[70vh] w-full bg-black" />;
  }
  if (mime.startsWith("audio/")) {
    return (
      <div className="px-6 py-12">
        <audio controls src={url} className="w-full" />
      </div>
    );
  }
  if (mime === "application/pdf") {
    return <iframe src={url} title={filename} className="block h-[80vh] w-full bg-white" />;
  }
  if (mime.startsWith("text/")) {
    return <TextPreview url={url} />;
  }
  return null;
}

function TextPreview({ url }: { url: string }) {
  const [text, setText] = useState<string>("");
  useEffect(() => {
    fetch(url).then((r) => r.text()).then(setText).catch(() => setText("Failed to load"));
  }, [url]);
  return (
    <pre className="max-h-[70vh] overflow-auto bg-slate-900 p-4 text-sm text-slate-100">
      {text}
    </pre>
  );
}

function isPreviewable(mime: string): boolean {
  return (
    mime.startsWith("image/") ||
    mime.startsWith("video/") ||
    mime.startsWith("audio/") ||
    mime === "application/pdf" ||
    mime.startsWith("text/")
  );
}
