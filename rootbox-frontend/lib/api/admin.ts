import type {
  Share,
  Analytics,
  ActivityLog,
  Settings,
  User,
  APIResponse,
} from "@/types/api";
import { api, apiCall, apiCallFull } from "./client";

// =============================================================================
// Shares
// =============================================================================

export interface CreateShareInput {
  file_id?: string;
  folder_id?: string;
  is_public: boolean;
  password?: string;
  expires_at?: string;
  permission?: "view" | "download" | "edit";
  shared_with_user_id?: string;
}

export const shareApi = {
  create: (input: CreateShareInput) =>
    apiCall<Share>({ url: "/shares/", method: "POST", data: input }),

  list: (page = 1, perPage = 20) =>
    apiCallFull<Share[]>({ url: `/shares/?page=${page}&per_page=${perPage}`, method: "GET" }),

  update: (id: string, updates: Partial<{ expires_at: string; password: string; permission: string }>) =>
    api.patch(`/shares/${id}`, updates),

  revoke: (id: string) => api.delete(`/shares/${id}`),

  // Public access (no auth)
  publicGet: async (token: string, password?: string) => {
    const sp = new URLSearchParams();
    if (password) sp.set("password", password);
    const url = `/s/${token}${sp.toString() ? "?" + sp : ""}`;
    return apiCall<{
      file: { filename: string; size: number; mime_type: string };
      permission: string;
      requires_password: boolean;
      is_public: boolean;
      expires_at?: string;
      view_count: number;
      shared_by: string;
    }>({ url, method: "GET" });
  },

  publicVerify: (token: string, password: string) =>
    api.post<APIResponse>(`/s/${token}/verify`, { password }),

  publicDownloadUrl: (token: string, password?: string) => {
    const sp = new URLSearchParams();
    if (password) sp.set("password", password);
    return `${process.env.NEXT_PUBLIC_API_URL}/s/${token}/download${sp.toString() ? "?" + sp : ""}`;
  },
};

// =============================================================================
// User Profile
// =============================================================================

export const userApi = {
  getMe: () => apiCall<User>({ url: "/users/me", method: "GET" }),

  updateProfile: (updates: { full_name?: string; email?: string }) =>
    apiCall<User>({ url: "/users/me", method: "PATCH", data: updates }),

  changePassword: (current: string, next: string) =>
    apiCall<null>({
      url: "/users/me/change-password",
      method: "POST",
      data: { current_password: current, new_password: next },
    }),

  getStorage: () =>
    apiCall<{ used: number; quota: number; percentage: number }>({
      url: "/users/me/storage",
      method: "GET",
    }),

  getActivity: (page = 1, perPage = 20) =>
    apiCallFull<ActivityLog[]>({
      url: `/users/me/activity?page=${page}&per_page=${perPage}`,
      method: "GET",
    }),

  uploadAvatar: (file: File) => {
    const formData = new FormData();
    formData.append("avatar", file);
    return api.post<APIResponse<{ avatar_url: string }>>(
      "/users/me/avatar",
      formData,
      { headers: { "Content-Type": "multipart/form-data" } }
    );
  },

  deleteAvatar: () => api.delete("/users/me/avatar"),

  // 2FA
  get2FAStatus: () =>
    apiCall<{
      enabled: boolean;
      setup_in_progress: boolean;
      backup_codes_remaining: number;
      enabled_at?: string;
      last_used_at?: string;
    }>({ url: "/users/me/2fa", method: "GET" }),

  setup2FA: () =>
    apiCall<{ secret: string; qr_code: string; uri: string }>({
      url: "/users/me/2fa/setup",
      method: "POST",
    }),

  enable2FA: (code: string) =>
    apiCall<{ enabled: boolean; backup_codes: string[] }>({
      url: "/users/me/2fa/enable",
      method: "POST",
      data: { code },
    }),

  disable2FA: (password: string) =>
    apiCall<null>({
      url: "/users/me/2fa/disable",
      method: "POST",
      data: { password },
    }),
};

// =============================================================================
// Admin
// =============================================================================

export interface AdminUserInput {
  username: string;
  email: string;
  password: string;
  full_name: string;
  role?: "user" | "admin";
  quota?: number;
}

export const adminApi = {
  listUsers: (params: { status?: string; search?: string; page?: number; per_page?: number } = {}) => {
    const sp = new URLSearchParams();
    if (params.status) sp.set("status", params.status);
    if (params.search) sp.set("search", params.search);
    sp.set("page", String(params.page || 1));
    sp.set("per_page", String(params.per_page || 20));
    return apiCallFull<User[]>({ url: `/admin/users?${sp}`, method: "GET" });
  },

  getUser: (id: string) => apiCall<User>({ url: `/admin/users/${id}`, method: "GET" }),

  createUser: (input: AdminUserInput) =>
    apiCall<User>({ url: "/admin/users", method: "POST", data: input }),

  updateUser: (id: string, updates: { full_name?: string; email?: string; role?: string }) =>
    api.patch(`/admin/users/${id}`, updates),

  suspendUser: (id: string, reason?: string) =>
    api.post(`/admin/users/${id}/suspend`, { reason }),

  activateUser: (id: string) => api.post(`/admin/users/${id}/activate`),

  updateQuota: (id: string, quota: number) =>
    api.patch(`/admin/users/${id}/quota`, { quota }),

  deleteUser: (id: string) => api.delete(`/admin/users/${id}`),

  resetUserPassword: (id: string) =>
    api.post(`/admin/users/${id}/reset-password`),

  getAnalytics: () =>
    apiCall<Analytics>({ url: "/admin/analytics", method: "GET" }),

  getActivityLog: (params: { user_id?: string; action?: string; page?: number; per_page?: number } = {}) => {
    const sp = new URLSearchParams();
    if (params.user_id) sp.set("user_id", params.user_id);
    if (params.action) sp.set("action", params.action);
    sp.set("page", String(params.page || 1));
    sp.set("per_page", String(params.per_page || 50));
    return apiCallFull<ActivityLog[]>({ url: `/admin/activity-log?${sp}`, method: "GET" });
  },

  getSettings: () => apiCall<Settings>({ url: "/admin/settings", method: "GET" }),

  updateSettings: (updates: Partial<Settings>) =>
    apiCall<Settings>({ url: "/admin/settings", method: "PATCH", data: updates }),
};
