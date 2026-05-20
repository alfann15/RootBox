"use client";

import { useState, useRef, useEffect } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  MenuIcon,
  ChevronDownIcon,
  UserIcon,
  LogOutIcon,
  HardDriveIcon,
  SearchIcon,
} from "lucide-react";
import { useAuthStore } from "@/store/auth";
import { formatBytes, cn } from "@/lib/utils";
import { UserAvatar } from "@/components/ui/user-avatar";
import { useKeyboardShortcut } from "@/hooks/use-keyboard-shortcut";
import type { User } from "@/types/api";

interface HeaderProps {
  user: User | null;
  onMenuClick: () => void;
}

export default function Header({ user, onMenuClick }: HeaderProps) {
  const router = useRouter();
  const logout = useAuthStore((s) => s.logout);
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);

  // Ctrl+K / Cmd+K → focus search bar
  useKeyboardShortcut({ key: "k", ctrlOrMeta: true }, () => {
    searchInputRef.current?.focus();
    searchInputRef.current?.select();
  });

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  async function handleLogout() {
    await logout();
    router.push("/login");
  }

  function handleSearchSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const input = form.querySelector<HTMLInputElement>('input[name="q"]');
    const q = input?.value.trim();
    if (q) router.push(`/search?q=${encodeURIComponent(q)}`);
  }

  return (
    <header className="sticky top-0 z-20 border-b border-slate-200 bg-white/80 backdrop-blur-md dark:border-slate-700 dark:bg-slate-800/80">
      <div className="flex items-center justify-between gap-4 px-4 py-3 lg:px-6">
        {/* Mobile menu button */}
        <button
          onClick={onMenuClick}
          className="rounded-lg p-2 text-slate-600 transition hover:bg-slate-100 lg:hidden dark:text-slate-300 dark:hover:bg-slate-700"
          aria-label="Open menu"
        >
          <MenuIcon className="h-5 w-5" />
        </button>

        {/* Search bar */}
        <form
          onSubmit={handleSearchSubmit}
          className="hidden flex-1 max-w-md sm:block"
        >
          <div className="relative">
            <SearchIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              ref={searchInputRef}
              type="search"
              name="q"
              placeholder="Search files..."
              className="block w-full rounded-lg border border-slate-300 bg-slate-50 py-2 pl-10 pr-12 text-sm text-slate-900 transition focus:border-blue-500 focus:bg-white focus:ring-2 focus:ring-blue-500/20 dark:border-slate-600 dark:bg-slate-700 dark:text-white dark:focus:bg-slate-700"
            />
            <kbd className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 rounded border border-slate-300 bg-white px-1.5 py-0.5 text-[10px] font-medium text-slate-500 dark:border-slate-600 dark:bg-slate-800">
              Ctrl K
            </kbd>
          </div>
        </form>

        <div className="flex items-center gap-3">
          {/* Storage indicator */}
          {user?.storage && (
            <StorageIndicator
              used={user.storage.used}
              quota={user.storage.quota}
              percentage={user.storage.percentage}
            />
          )}

          {/* User menu */}
          <div className="relative" ref={menuRef}>
            <button
              onClick={() => setMenuOpen(!menuOpen)}
              className="flex items-center gap-2 rounded-lg p-1.5 transition hover:bg-slate-100 dark:hover:bg-slate-700"
            >
              <UserAvatar
                userId="me"
                hasAvatar={!!user?.avatar_url}
                fullName={user?.full_name || "?"}
                size={36}
              />
              <div className="hidden text-left sm:block">
                <div className="text-sm font-medium text-slate-900 dark:text-white">
                  {user?.full_name}
                </div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  @{user?.username}
                </div>
              </div>
              <ChevronDownIcon
                className={cn(
                  "h-4 w-4 text-slate-500 transition-transform",
                  menuOpen && "rotate-180"
                )}
              />
            </button>

            {menuOpen && (
              <div className="absolute right-0 mt-2 w-60 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-lg dark:border-slate-700 dark:bg-slate-800">
                <div className="border-b border-slate-200 px-4 py-3 dark:border-slate-700">
                  <p className="text-sm font-semibold text-slate-900 dark:text-white">
                    {user?.full_name}
                  </p>
                  <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                    {user?.email}
                  </p>
                  {user?.role === "admin" && (
                    <span className="mt-1.5 inline-block rounded-md bg-purple-100 px-2 py-0.5 text-xs font-semibold text-purple-700 dark:bg-purple-900/30 dark:text-purple-300">
                      Administrator
                    </span>
                  )}
                </div>
                <div className="py-1">
                  <Link
                    href="/profile"
                    onClick={() => setMenuOpen(false)}
                    className="flex items-center gap-2 px-4 py-2 text-sm text-slate-700 transition hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-700"
                  >
                    <UserIcon className="h-4 w-4" />
                    My Profile
                  </Link>
                  <button
                    onClick={handleLogout}
                    className="flex w-full items-center gap-2 px-4 py-2 text-left text-sm text-red-600 transition hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                  >
                    <LogOutIcon className="h-4 w-4" />
                    Sign Out
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}

function StorageIndicator({
  used,
  quota,
  percentage,
}: {
  used: number;
  quota: number;
  percentage: number;
}) {
  const colorClass =
    percentage >= 90
      ? "from-red-400 to-red-600"
      : percentage >= 75
      ? "from-amber-400 to-orange-500"
      : "from-sky-400 to-blue-600";

  return (
    <div className="hidden flex-col items-end md:flex">
      <div className="flex items-center gap-1.5 text-xs font-medium text-slate-600 dark:text-slate-400">
        <HardDriveIcon className="h-3.5 w-3.5" />
        <span>
          {formatBytes(used)} / {formatBytes(quota)}
        </span>
      </div>
      <div className="mt-1.5 h-1.5 w-36 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
        <div
          className={cn("h-full bg-gradient-to-r transition-all", colorClass)}
          style={{ width: `${Math.min(100, percentage)}%` }}
        />
      </div>
    </div>
  );
}
