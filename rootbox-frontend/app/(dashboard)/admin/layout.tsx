"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  BarChart3Icon,
  UsersIcon,
  SettingsIcon,
  ActivityIcon,
} from "lucide-react";
import { useAuthGuard } from "@/hooks/use-auth-guard";
import { Loader2Icon } from "lucide-react";
import { cn } from "@/lib/utils";

const items = [
  { label: "Overview", href: "/admin", icon: BarChart3Icon, exact: true },
  { label: "Users", href: "/admin/users", icon: UsersIcon },
  { label: "Activity", href: "/admin/activity", icon: ActivityIcon },
  { label: "Settings", href: "/admin/settings", icon: SettingsIcon },
];

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const { isReady } = useAuthGuard({ adminOnly: true });
  const pathname = usePathname();

  if (!isReady) {
    return (
      <div className="flex h-64 items-center justify-center">
        <Loader2Icon className="h-8 w-8 animate-spin text-blue-500" />
      </div>
    );
  }

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">
          Admin Dashboard
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          Manage users, view analytics, and configure system settings.
        </p>
      </div>

      {/* Sub-navigation tabs */}
      <div className="mb-6 flex flex-wrap gap-1 border-b border-slate-200 dark:border-slate-700">
        {items.map((item) => {
          const Icon = item.icon;
          const active = item.exact
            ? pathname === item.href
            : pathname === item.href || pathname.startsWith(item.href + "/");
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-2 border-b-2 px-4 py-2 text-sm font-medium transition -mb-px",
                active
                  ? "border-blue-600 text-blue-600 dark:text-blue-400"
                  : "border-transparent text-slate-500 hover:text-slate-700 dark:hover:text-slate-200"
              )}
            >
              <Icon className="h-4 w-4" />
              {item.label}
            </Link>
          );
        })}
      </div>

      {children}
    </div>
  );
}
