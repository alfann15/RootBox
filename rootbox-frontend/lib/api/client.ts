import axios, {
  type AxiosError,
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig,
} from "axios";
import type { APIResponse } from "@/types/api";

const API_URL =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

const ACCESS_TOKEN_KEY = "rb_access_token";
const REFRESH_TOKEN_KEY = "rb_refresh_token";

// =============================================================================
// Token storage (localStorage)
// =============================================================================

export const tokenStorage = {
  getAccess(): string | null {
    if (typeof window === "undefined") return null;
    return localStorage.getItem(ACCESS_TOKEN_KEY);
  },
  getRefresh(): string | null {
    if (typeof window === "undefined") return null;
    return localStorage.getItem(REFRESH_TOKEN_KEY);
  },
  set(access: string, refresh: string) {
    if (typeof window === "undefined") return;
    localStorage.setItem(ACCESS_TOKEN_KEY, access);
    localStorage.setItem(REFRESH_TOKEN_KEY, refresh);
  },
  clear() {
    if (typeof window === "undefined") return;
    localStorage.removeItem(ACCESS_TOKEN_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
  },
};

// =============================================================================
// Axios instance
// =============================================================================

export const api: AxiosInstance = axios.create({
  baseURL: API_URL,
  headers: { "Content-Type": "application/json" },
});

// Request interceptor: attach Authorization header
api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = tokenStorage.getAccess();
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Response interceptor: auto refresh on 401
let isRefreshing = false;
let pendingQueue: Array<(token: string | null) => void> = [];

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<APIResponse>) => {
    const originalRequest = error.config as
      | (InternalAxiosRequestConfig & { _retry?: boolean })
      | undefined;

    if (
      error.response?.status === 401 &&
      originalRequest &&
      !originalRequest._retry &&
      !originalRequest.url?.includes("/auth/")
    ) {
      const refresh = tokenStorage.getRefresh();
      if (!refresh) {
        tokenStorage.clear();
        if (
          typeof window !== "undefined" &&
          !isPublicPath(window.location.pathname)
        ) {
          window.location.href = "/login";
        }
        return Promise.reject(error);
      }

      if (isRefreshing) {
        // Queue this request
        return new Promise((resolve, reject) => {
          pendingQueue.push((token) => {
            if (!token) {
              reject(error);
              return;
            }
            originalRequest.headers!.Authorization = `Bearer ${token}`;
            resolve(api(originalRequest));
          });
        });
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        const refreshResp = await axios.post<APIResponse<{ access_token: string; refresh_token: string }>>(
          `${API_URL}/auth/refresh`,
          { refresh_token: refresh }
        );
        const newAccess = refreshResp.data.data!.access_token;
        const newRefresh = refreshResp.data.data!.refresh_token;
        tokenStorage.set(newAccess, newRefresh);

        pendingQueue.forEach((cb) => cb(newAccess));
        pendingQueue = [];

        originalRequest.headers!.Authorization = `Bearer ${newAccess}`;
        return api(originalRequest);
      } catch (refreshErr) {
        pendingQueue.forEach((cb) => cb(null));
        pendingQueue = [];
        tokenStorage.clear();
        if (typeof window !== "undefined" && !isPublicPath(window.location.pathname)) {
          window.location.href = "/login";
        }
        return Promise.reject(refreshErr);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  }
);

// isPublicPath cek apakah pathname adalah halaman public (auth pages, share viewer)
function isPublicPath(pathname: string): boolean {
  return (
    pathname.startsWith("/login") ||
    pathname.startsWith("/register") ||
    pathname.startsWith("/forgot-password") ||
    pathname.startsWith("/reset-password") ||
    pathname.startsWith("/verify-email") ||
    pathname.startsWith("/s/")
  );
}

// =============================================================================
// Helpers
// =============================================================================

/**
 * Extract error message dari APIResponse error.
 */
export function extractErrorMessage(err: unknown): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as APIResponse | undefined;
    if (data?.message) return data.message;
    if (err.message) return err.message;
  }
  if (err instanceof Error) return err.message;
  return "An unknown error occurred";
}

/**
 * Wrapper untuk call API dan extract data dari response wrapper.
 */
export async function apiCall<T>(
  config: AxiosRequestConfig
): Promise<T> {
  const resp = await api.request<APIResponse<T>>(config);
  if (!resp.data.success) {
    throw new Error(resp.data.message || "Request failed");
  }
  return resp.data.data as T;
}

/**
 * Wrapper untuk call API dan return APIResponse penuh (untuk akses meta pagination).
 */
export async function apiCallFull<T>(
  config: AxiosRequestConfig
): Promise<APIResponse<T>> {
  const resp = await api.request<APIResponse<T>>(config);
  return resp.data;
}
