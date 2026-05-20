"use client";

import { useState, useRef, useEffect } from "react";
import {
  LayoutGridIcon,
  ListIcon,
  ArrowUpDownIcon,
  FilterIcon,
  CheckIcon,
  XIcon,
  Grid2x2Icon,
  Grid3x3Icon,
} from "lucide-react";
import { cn } from "@/lib/utils";

export type ViewMode = "grid" | "list";
export type GridSize = "small" | "medium" | "large";
export type SortKey = "name" | "size" | "created_at" | "updated_at";
export type SortOrder = "asc" | "desc";
export type FilterType = "" | "image" | "video" | "audio" | "document" | "archive" | "text";

interface ToolbarProps {
  view: ViewMode;
  onViewChange: (v: ViewMode) => void;
  gridSize: GridSize;
  onGridSizeChange: (s: GridSize) => void;
  sortKey: SortKey;
  sortOrder: SortOrder;
  onSortChange: (key: SortKey, order: SortOrder) => void;
  filterType: FilterType;
  onFilterChange: (f: FilterType) => void;
}

const sortOptions: { key: SortKey; label: string }[] = [
  { key: "name", label: "Name" },
  { key: "size", label: "Size" },
  { key: "created_at", label: "Date created" },
  { key: "updated_at", label: "Date modified" },
];

const filterOptions: { value: FilterType; label: string }[] = [
  { value: "", label: "All files" },
  { value: "image", label: "Images" },
  { value: "video", label: "Videos" },
  { value: "audio", label: "Audio" },
  { value: "document", label: "Documents" },
  { value: "archive", label: "Archives" },
  { value: "text", label: "Text" },
];

export function FilesToolbar({
  view,
  onViewChange,
  gridSize,
  onGridSizeChange,
  sortKey,
  sortOrder,
  onSortChange,
  filterType,
  onFilterChange,
}: ToolbarProps) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <FilterMenu value={filterType} onChange={onFilterChange} />
      <SortMenu sortKey={sortKey} sortOrder={sortOrder} onChange={onSortChange} />
      {view === "grid" && (
        <GridSizeToggle value={gridSize} onChange={onGridSizeChange} />
      )}
      <ViewToggle value={view} onChange={onViewChange} />
    </div>
  );
}

function GridSizeToggle({
  value,
  onChange,
}: {
  value: GridSize;
  onChange: (v: GridSize) => void;
}) {
  const sizes: { key: GridSize; label: string; icon: React.ReactNode }[] = [
    { key: "small", label: "Small", icon: <Grid3x3Icon className="h-4 w-4" /> },
    { key: "medium", label: "Medium", icon: <Grid2x2Icon className="h-4 w-4" /> },
    { key: "large", label: "Large", icon: <LayoutGridIcon className="h-4 w-4" /> },
  ];
  return (
    <div className="flex rounded-lg border border-slate-300 bg-white p-0.5 dark:border-slate-600 dark:bg-slate-800">
      {sizes.map((s) => (
        <button
          key={s.key}
          onClick={() => onChange(s.key)}
          title={`${s.label} grid`}
          className={cn(
            "rounded-md px-2 py-1.5 transition",
            value === s.key
              ? "bg-slate-100 text-slate-900 dark:bg-slate-700 dark:text-white"
              : "text-slate-500 hover:bg-slate-50 dark:hover:bg-slate-700/50"
          )}
        >
          {s.icon}
        </button>
      ))}
    </div>
  );
}

function ViewToggle({
  value,
  onChange,
}: {
  value: ViewMode;
  onChange: (v: ViewMode) => void;
}) {
  return (
    <div className="flex rounded-lg border border-slate-300 bg-white p-0.5 dark:border-slate-600 dark:bg-slate-800">
      <button
        onClick={() => onChange("grid")}
        title="Grid view"
        className={cn(
          "rounded-md px-2 py-1.5 transition",
          value === "grid"
            ? "bg-slate-100 text-slate-900 dark:bg-slate-700 dark:text-white"
            : "text-slate-500 hover:bg-slate-50 dark:hover:bg-slate-700/50"
        )}
      >
        <LayoutGridIcon className="h-4 w-4" />
      </button>
      <button
        onClick={() => onChange("list")}
        title="List view"
        className={cn(
          "rounded-md px-2 py-1.5 transition",
          value === "list"
            ? "bg-slate-100 text-slate-900 dark:bg-slate-700 dark:text-white"
            : "text-slate-500 hover:bg-slate-50 dark:hover:bg-slate-700/50"
        )}
      >
        <ListIcon className="h-4 w-4" />
      </button>
    </div>
  );
}

function SortMenu({
  sortKey,
  sortOrder,
  onChange,
}: {
  sortKey: SortKey;
  sortOrder: SortOrder;
  onChange: (key: SortKey, order: SortOrder) => void;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  const currentLabel = sortOptions.find((s) => s.key === sortKey)?.label || "Sort";

  return (
    <div className="relative" ref={ref}>
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
      >
        <ArrowUpDownIcon className="h-4 w-4" />
        <span className="hidden sm:inline">
          {currentLabel} ({sortOrder === "asc" ? "↑" : "↓"})
        </span>
      </button>

      {open && (
        <div className="absolute right-0 z-30 mt-2 w-48 overflow-hidden rounded-lg border border-slate-200 bg-white py-1 shadow-lg dark:border-slate-700 dark:bg-slate-800">
          {sortOptions.map((opt) => (
            <button
              key={opt.key}
              onClick={() => {
                if (sortKey === opt.key) {
                  onChange(opt.key, sortOrder === "asc" ? "desc" : "asc");
                } else {
                  onChange(opt.key, "asc");
                }
              }}
              className={cn(
                "flex w-full items-center justify-between px-3 py-2 text-left text-sm transition hover:bg-slate-100 dark:hover:bg-slate-700",
                sortKey === opt.key
                  ? "font-medium text-blue-600 dark:text-blue-400"
                  : "text-slate-700 dark:text-slate-200"
              )}
            >
              <span>{opt.label}</span>
              {sortKey === opt.key && (
                <span className="text-xs">{sortOrder === "asc" ? "↑" : "↓"}</span>
              )}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function FilterMenu({
  value,
  onChange,
}: {
  value: FilterType;
  onChange: (v: FilterType) => void;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  const currentLabel = filterOptions.find((f) => f.value === value)?.label || "Filter";

  return (
    <div className="relative" ref={ref}>
      <button
        onClick={() => setOpen(!open)}
        className={cn(
          "flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-sm transition",
          value
            ? "border-blue-500 bg-blue-50 text-blue-700 dark:border-blue-400 dark:bg-blue-900/30 dark:text-blue-300"
            : "border-slate-300 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
        )}
      >
        <FilterIcon className="h-4 w-4" />
        <span className="hidden sm:inline">{currentLabel}</span>
        {value && (
          <span
            onClick={(e) => {
              e.stopPropagation();
              onChange("");
            }}
            className="ml-1 rounded p-0.5 hover:bg-blue-200 dark:hover:bg-blue-700"
          >
            <XIcon className="h-3 w-3" />
          </span>
        )}
      </button>

      {open && (
        <div className="absolute right-0 z-30 mt-2 w-48 overflow-hidden rounded-lg border border-slate-200 bg-white py-1 shadow-lg dark:border-slate-700 dark:bg-slate-800">
          {filterOptions.map((opt) => (
            <button
              key={opt.value}
              onClick={() => {
                onChange(opt.value);
                setOpen(false);
              }}
              className={cn(
                "flex w-full items-center justify-between px-3 py-2 text-left text-sm transition hover:bg-slate-100 dark:hover:bg-slate-700",
                value === opt.value
                  ? "font-medium text-blue-600 dark:text-blue-400"
                  : "text-slate-700 dark:text-slate-200"
              )}
            >
              <span>{opt.label}</span>
              {value === opt.value && <CheckIcon className="h-4 w-4" />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
