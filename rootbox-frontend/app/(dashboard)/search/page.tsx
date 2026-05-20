"use client";

import { Suspense, useEffect, useState, useCallback } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { toast } from "sonner";
import {
  SearchIcon,
  Loader2Icon,
  FilterIcon,
  XIcon,
  CalendarIcon,
  HardDriveIcon,
} from "lucide-react";
import { searchApi, fileApi } from "@/lib/api/files";
import { extractErrorMessage } from "@/lib/api/client";
import { FileTypeIcon } from "@/components/files/file-icon";
import { AuthImage } from "@/components/ui/auth-image";
import { FilePreview } from "@/components/files/file-preview";
import { formatBytes, formatRelativeTime, cn } from "@/lib/utils";
import type { FileItem, PaginationMeta } from "@/types/api";

type FileType = "" | "image" | "video" | "audio" | "document" | "archive" | "text";

const fileTypes: { value: FileType; label: string }[] = [
  { value: "", label: "All types" },
  { value: "image", label: "Images" },
  { value: "video", label: "Videos" },
  { value: "audio", label: "Audio" },
  { value: "text", label: "Text" },
  { value: "document", label: "Documents" },
  { value: "archive", label: "Archives" },
];

export default function SearchPage() {
  return (
    <Suspense fallback={<LoadingState />}>
      <SearchPageContent />
    </Suspense>
  );
}

function LoadingState() {
  return (
    <div className="flex h-64 items-center justify-center">
      <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
    </div>
  );
}

function SearchPageContent() {
  const router = useRouter();
  const params = useSearchParams();
  const initialQuery = params.get("q") || "";

  const [query, setQuery] = useState(initialQuery);
  const [debouncedQuery, setDebouncedQuery] = useState(initialQuery);
  const [type, setType] = useState<FileType>("");
  const [sizeMin, setSizeMin] = useState("");
  const [dateFrom, setDateFrom] = useState("");
  const [showFilters, setShowFilters] = useState(false);

  const [results, setResults] = useState<FileItem[]>([]);
  const [meta, setMeta] = useState<PaginationMeta | null>(null);
  const [loading, setLoading] = useState(false);
  const [previewFile, setPreviewFile] = useState<FileItem | null>(null);
  const [hasSearched, setHasSearched] = useState(false);

  // Debounce query
  useEffect(() => {
    const t = setTimeout(() => setDebouncedQuery(query), 350);
    return () => clearTimeout(t);
  }, [query]);

  // Sync with URL ?q=
  useEffect(() => {
    const sp = new URLSearchParams();
    if (debouncedQuery) sp.set("q", debouncedQuery);
    const qs = sp.toString();
    router.replace(`/search${qs ? `?${qs}` : ""}`, { scroll: false });
  }, [debouncedQuery, router]);

  const doSearch = useCallback(async () => {
    if (!debouncedQuery && !type && !sizeMin && !dateFrom) {
      setResults([]);
      setMeta(null);
      setHasSearched(false);
      return;
    }
    setLoading(true);
    setHasSearched(true);
    try {
      const resp = await searchApi.search({
        q: debouncedQuery || undefined,
        type: type || undefined,
        size_min: sizeMin ? parseInt(sizeMin) * 1024 : undefined, // KB to bytes
        date_from: dateFrom ? new Date(dateFrom).toISOString() : undefined,
        per_page: 50,
      });
      setResults(resp.data || []);
      setMeta(resp.meta || null);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [debouncedQuery, type, sizeMin, dateFrom]);

  useEffect(() => {
    doSearch();
  }, [doSearch]);

  const hasActiveFilters = !!(type || sizeMin || dateFrom);

  function clearFilters() {
    setType("");
    setSizeMin("");
    setDateFrom("");
  }

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Search</h1>
        <p className="mt-1 text-sm text-slate-500">
          Find files across your storage with fuzzy match support.
        </p>
      </div>

      {/* Search bar */}
      <div className="mb-4 flex flex-wrap gap-2">
        <div className="relative min-w-[200px] flex-1">
          <SearchIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <input
            type="search"
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search files... (typos OK)"
            className="block w-full rounded-lg border border-slate-300 bg-white py-2 pl-10 pr-3 text-sm text-slate-900 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-800 dark:text-white"
          />
        </div>
        <button
          onClick={() => setShowFilters(!showFilters)}
          className={cn(
            "flex items-center gap-2 rounded-lg border px-4 py-2 text-sm font-medium transition",
            showFilters || hasActiveFilters
              ? "border-blue-500 bg-blue-50 text-blue-700 dark:border-blue-400 dark:bg-blue-900/30 dark:text-blue-300"
              : "border-slate-300 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200"
          )}
        >
          <FilterIcon className="h-4 w-4" />
          Filters
          {hasActiveFilters && (
            <span className="rounded-full bg-blue-600 px-1.5 py-0.5 text-xs text-white">
              {[type, sizeMin, dateFrom].filter(Boolean).length}
            </span>
          )}
        </button>
      </div>

      {/* Filters panel */}
      {showFilters && (
        <div className="mb-4 rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-800">
          <div className="grid gap-4 sm:grid-cols-3">
            <div>
              <label className="mb-1.5 block text-xs font-medium text-slate-600 dark:text-slate-300">
                File type
              </label>
              <select
                value={type}
                onChange={(e) => setType(e.target.value as FileType)}
                className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-blue-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              >
                {fileTypes.map((t) => (
                  <option key={t.value} value={t.value}>
                    {t.label}
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label className="mb-1.5 flex items-center gap-1 text-xs font-medium text-slate-600 dark:text-slate-300">
                <HardDriveIcon className="h-3.5 w-3.5" />
                Min size (KB)
              </label>
              <input
                type="number"
                min="0"
                value={sizeMin}
                onChange={(e) => setSizeMin(e.target.value)}
                placeholder="0"
                className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-blue-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              />
            </div>
            <div>
              <label className="mb-1.5 flex items-center gap-1 text-xs font-medium text-slate-600 dark:text-slate-300">
                <CalendarIcon className="h-3.5 w-3.5" />
                Created after
              </label>
              <input
                type="date"
                value={dateFrom}
                onChange={(e) => setDateFrom(e.target.value)}
                className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-blue-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
              />
            </div>
          </div>
          {hasActiveFilters && (
            <button
              onClick={clearFilters}
              className="mt-3 flex items-center gap-1 text-xs font-medium text-slate-500 hover:text-slate-700 dark:hover:text-slate-200"
            >
              <XIcon className="h-3 w-3" />
              Clear all filters
            </button>
          )}
        </div>
      )}

      {/* Results */}
      {loading ? (
        <div className="flex h-64 items-center justify-center">
          <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
        </div>
      ) : !hasSearched ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <SearchIcon className="mx-auto h-12 w-12 text-slate-300" />
          <p className="mt-3 text-slate-500">Type to search your files</p>
          <p className="text-xs text-slate-400">
            Fuzzy match supported — typos like &quot;invioce&quot; will still find &quot;invoice&quot;
          </p>
        </div>
      ) : results.length === 0 ? (
        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center dark:border-slate-700 dark:bg-slate-800">
          <p className="text-slate-500">No files match your search</p>
          <p className="text-xs text-slate-400">Try different keywords or clear filters</p>
        </div>
      ) : (
        <>
          <p className="mb-3 text-sm text-slate-500">
            Found {meta?.total || results.length} result{(meta?.total || 0) !== 1 ? "s" : ""}
          </p>
          <div className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-slate-200 bg-slate-50 text-xs font-medium uppercase tracking-wider text-slate-500 dark:border-slate-700 dark:bg-slate-900/50 dark:text-slate-400">
                <tr>
                  <th className="px-4 py-3">Name</th>
                  <th className="hidden px-4 py-3 sm:table-cell">Size</th>
                  <th className="hidden px-4 py-3 md:table-cell">Modified</th>
                  <th className="hidden px-4 py-3 lg:table-cell">Type</th>
                  <th className="px-4 py-3 text-right">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 dark:divide-slate-700">
                {results.map((file) => (
                  <tr
                    key={file.id}
                    onDoubleClick={() => setPreviewFile(file)}
                    className="cursor-pointer transition hover:bg-slate-50 dark:hover:bg-slate-700/50"
                  >
                    <td className="px-4 py-2.5">
                      <div className="flex items-center gap-3">
                        {file.has_thumbnail ? (
                          <div className="h-8 w-8 flex-shrink-0 overflow-hidden rounded bg-slate-100 dark:bg-slate-700">
                            <AuthImage
                              url={`/files/${file.id}/thumbnail`}
                              alt={file.filename}
                              className="h-full w-full object-cover"
                              fallback={<FileTypeIcon mime={file.mime_type} size={20} />}
                            />
                          </div>
                        ) : (
                          <FileTypeIcon mime={file.mime_type} size={20} />
                        )}
                        <span className="font-medium text-slate-900 dark:text-white">
                          {file.filename}
                        </span>
                      </div>
                    </td>
                    <td className="hidden px-4 py-2.5 text-slate-500 sm:table-cell">
                      {formatBytes(file.size)}
                    </td>
                    <td className="hidden px-4 py-2.5 text-slate-500 md:table-cell">
                      {formatRelativeTime(file.updated_at || file.created_at)}
                    </td>
                    <td className="hidden px-4 py-2.5 text-slate-500 lg:table-cell">
                      {prettifyMime(file.mime_type)}
                    </td>
                    <td className="px-4 py-2.5 text-right">
                      <div className="flex justify-end gap-1">
                        <button
                          onClick={() => setPreviewFile(file)}
                          className="rounded-md px-2 py-1 text-xs font-medium text-blue-600 hover:bg-blue-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
                        >
                          Preview
                        </button>
                        <button
                          onClick={() => {
                            if (file.folder_id) {
                              router.push(`/files?folder=${file.folder_id}`);
                            } else {
                              router.push(`/files`);
                            }
                          }}
                          className="rounded-md px-2 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-700"
                        >
                          Go to folder
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      <FilePreview file={previewFile} onClose={() => setPreviewFile(null)} />

      {/* keep fileApi referenced (avoids unused warning if linter strict) */}
      {false && <button onClick={() => fileApi.download("", "")} hidden />}
    </div>
  );
}

function prettifyMime(mime: string): string {
  if (mime === "application/pdf") return "PDF";
  if (mime === "application/zip") return "ZIP";
  if (mime.startsWith("image/")) return "Image";
  if (mime.startsWith("video/")) return "Video";
  if (mime.startsWith("audio/")) return "Audio";
  if (mime.startsWith("text/")) return "Text";
  return mime.split(";")[0].split("/")[1]?.toUpperCase() || mime;
}
