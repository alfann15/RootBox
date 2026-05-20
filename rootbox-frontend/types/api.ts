// API standard response wrapper
export interface APIResponse<T = unknown> {
  success: boolean;
  message?: string;
  data?: T;
  error?: { code: string; details?: unknown };
  meta?: PaginationMeta;
}

export interface PaginationMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
}

// User
export interface User {
  id: string;
  username: string;
  email: string;
  full_name: string;
  avatar_url?: string | null;
  role: "admin" | "user";
  status: "unverified" | "active" | "suspended";
  storage: StorageInfo;
  last_login_at?: string | null;
  created_at: string;
}

export interface StorageInfo {
  used: number;
  quota: number;
  percentage: number;
  files_count?: number;
  folders_count?: number;
}

// Auth
export interface LoginResult {
  user: User;
  tokens: {
    access_token: string;
    refresh_token: string;
    expires_in: number;
  };
}

// File
export interface FileItem {
  id: string;
  filename: string;
  original_name?: string;
  size: number;
  mime_type: string;
  folder_id?: string | null;
  extension?: string;
  checksum: string;
  has_thumbnail: boolean;
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

// Folder
export interface FolderItem {
  id: string;
  name: string;
  parent_id?: string | null;
  path: string;
  files_count?: number;
  subfolders_count?: number;
  created_at: string;
  updated_at: string;
}

export interface BreadcrumbItem {
  id: string | null;
  name: string;
}

export interface FolderContents {
  folder: FolderItem | null;
  breadcrumb: BreadcrumbItem[];
  subfolders: FolderItem[];
  files: FileItem[];
  pagination: PaginationMeta;
}

// Share
export interface Share {
  id: string;
  type?: "file" | "folder";
  file_id?: string;
  folder_id?: string;
  token: string;
  url: string;
  is_public: boolean;
  has_password: boolean;
  permission: "view" | "download" | "edit";
  expires_at?: string | null;
  view_count: number;
  download_count: number;
  created_at: string;
}

// Trash
export interface TrashItem {
  id: string;
  type: "file" | "folder";
  filename: string;
  size: number;
  mime_type: string;
  deleted_at: string;
  auto_delete_at: string;
  original_folder_id?: string;
}

// Activity log
export interface ActivityLog {
  id: string;
  action: string;
  ip_address?: string;
  user_agent?: string;
  metadata?: Record<string, unknown>;
  created_at: string;
  user?: { id: string; username: string };
}

// Admin: Analytics
export interface Analytics {
  users: {
    total: number;
    active: number;
    unverified: number;
    suspended: number;
    new_this_month: number;
  };
  storage: {
    total_used: number;
    total_quota: number;
    files_count: number;
    folders_count: number;
  };
  activity: {
    logins_today: number;
    uploads_today: number;
    downloads_today: number;
  };
}

// Settings
export type Settings = Record<string, unknown>;
