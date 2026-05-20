"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  FolderIcon,
  Trash2Icon,
  SearchIcon,
  Share2Icon,
  UserIcon,
  ShieldIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Logo } from "@/components/ui/logo";
import type { User } from "@/types/api";

interface SidebarProps {
  user: User | null;
  isOpen: boolean;
  onClose: () => void;
}

interface NavItem {
  label: string;
  href: string;
  icon: React.ReactNode;
  adminOnly?: boolean;
}

const navItems: NavItem[] = [
  { label: "My Files", href: "/files", icon: <FolderIcon className="h-5 w-5" /> },
  { label: "Search", href: "/search", icon: <SearchIcon className="h-5 w-5" /> },
  { label: "My Shares", href: "/shares", icon: <Share2Icon className="h-5 w-5" /> },
  { label: "Trash", href: "/trash", icon: <Trash2Icon className="h-5 w-5" /> },
  { label: "Profile", href: "/profile", icon: <UserIcon className="h-5 w-5" /> },
];

const adminItems: NavItem[] = [
  { label: "Admin Dashboard", href: "/admin", icon: <ShieldIcon className="h-5 w-5" />, adminOnly: true },
];

export default function Sidebar({ user, isOpen, onClose }: SidebarProps) {
  const pathname = usePathname();

  return (
    <>
      {/* Mobile overlay */}
      {isOpen && (
        <div
          className="fixed inset-0 z-30 bg-black/50 lg:hidden"
          onClick={onClose}
        />
      )}

      <aside
        className={cn(
          "fixed top-0 left-0 z-40 h-screen w-64 transform border-r border-slate-200 bg-white transition-transform dark:border-slate-700 dark:bg-slate-800 lg:translate-x-0",
          isOpen ? "translate-x-0" : "-translate-x-full"
        )}
      >
        <div className="flex h-full flex-col">
          {/* Logo */}
          <div className="flex items-center gap-3 border-b border-slate-200 px-5 py-4 dark:border-slate-700">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white p-1 shadow-sm ring-1 ring-slate-200 dark:bg-slate-700 dark:ring-slate-600">
              <Logo size={32} />
            </div>
            <div>
              <span className="text-lg font-bold text-slate-900 dark:text-white">
                RootBox
              </span>
              <p className="text-[10px] font-medium uppercase tracking-wider text-slate-400">
                Cloud Storage
              </p>
            </div>
          </div>

          {/* Nav */}
          <nav className="flex-1 space-y-1 overflow-y-auto p-3">
            {navItems.map((item) => (
              <NavLink
                key={item.href}
                item={item}
                active={pathname === item.href || pathname.startsWith(item.href + "/")}
              />
            ))}

            {user?.role === "admin" && (
              <>
                <div className="my-4 border-t border-slate-200 dark:border-slate-700" />
                <p className="mb-2 px-3 text-xs font-semibold uppercase tracking-wider text-slate-400">
                  Admin
                </p>
                {adminItems.map((item) => (
                  <NavLink
                    key={item.href}
                    item={item}
                    active={pathname.startsWith(item.href)}
                  />
                ))}
              </>
            )}
          </nav>

          {/* Footer */}
          <div className="border-t border-slate-200 p-4 dark:border-slate-700">
            <p className="text-xs text-slate-400">
              RootBox v1.0
            </p>
          </div>
        </div>
      </aside>
    </>
  );
}

function NavLink({ item, active }: { item: NavItem; active: boolean }) {
  return (
    <Link
      href={item.href}
      className={cn(
        "group relative flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-all",
        active
          ? "bg-blue-600 text-white shadow-sm shadow-blue-500/30 dark:bg-blue-500"
          : "text-slate-700 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-700 dark:hover:text-white"
      )}
    >
      <span
        className={cn(
          "transition-colors",
          active ? "text-white" : "text-slate-500 group-hover:text-slate-700 dark:group-hover:text-slate-200"
        )}
      >
        {item.icon}
      </span>
      {item.label}
    </Link>
  );
}
