"use client";

import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { User } from "@/types/api";
import { api, apiCall, tokenStorage } from "@/lib/api/client";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;

  setUser: (user: User | null) => void;
  login: (
    identifier: string,
    password: string,
    totpCode?: string
  ) => Promise<{ requires2FA: boolean }>;
  register: (input: RegisterInput) => Promise<void>;
  logout: () => Promise<void>;
  fetchMe: () => Promise<void>;
  hydrate: () => void;
}

interface RegisterInput {
  username: string;
  email: string;
  password: string;
  full_name: string;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      isAuthenticated: false,
      isLoading: false,

      setUser: (user) => set({ user, isAuthenticated: !!user }),

      login: async (identifier, password, totpCode) => {
        set({ isLoading: true });
        try {
          const res = await api.post("/auth/login", {
            identifier,
            password,
            totp_code: totpCode || undefined,
          });
          const data = res.data.data;

          // DEBUG
          console.log("[LOGIN] response:", res.data);
          console.log("[LOGIN] data:", data);
          console.log("[LOGIN] tokens:", data?.tokens);
          console.log("[LOGIN] 2fa required:", data?.two_factor_required);

          if (data.two_factor_required) {
            console.log("[LOGIN] returning requires2FA");
            return { requires2FA: true };
          }

          if (!data.tokens) {
            console.error("[LOGIN] NO TOKENS in response!");
            throw new Error("No tokens in login response");
          }

          tokenStorage.set(data.tokens.access_token, data.tokens.refresh_token);
          console.log(
            "[LOGIN] tokens saved:",
            !!localStorage.getItem("rb_access_token")
          );

          set({ user: data.user, isAuthenticated: true });
          return { requires2FA: false };
        } finally {
          set({ isLoading: false });
        }
      },

      register: async (input) => {
        set({ isLoading: true });
        try {
          await api.post("/auth/register", input);
        } finally {
          set({ isLoading: false });
        }
      },

      logout: async () => {
        const refresh = tokenStorage.getRefresh();
        try {
          if (refresh) {
            await api.post("/auth/logout", { refresh_token: refresh });
          }
        } catch {
          // ignore
        }
        tokenStorage.clear();
        set({ user: null, isAuthenticated: false });
      },

      fetchMe: async () => {
        if (!tokenStorage.getAccess()) {
          set({ user: null, isAuthenticated: false });
          return;
        }
        try {
          const user = await apiCall<User>({ url: "/users/me", method: "GET" });
          set({ user, isAuthenticated: true });
        } catch {
          set({ user: null, isAuthenticated: false });
          tokenStorage.clear();
        }
      },

      hydrate: () => {
        // Triggered on app mount - if has token, fetch user
        if (tokenStorage.getAccess() && !get().user) {
          get().fetchMe();
        }
      },
    }),
    {
      name: "rb-auth",
      partialize: (state) => ({ user: state.user }),
    }
  )
);
