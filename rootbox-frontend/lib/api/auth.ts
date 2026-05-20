import { apiCall, api } from "./client";

export const authApi = {
  verifyEmail: (token: string) =>
    apiCall<null>({ url: `/auth/verify-email?token=${token}`, method: "GET" }),

  resendVerification: (email: string) =>
    apiCall<null>({ url: "/auth/resend-verification", method: "POST", data: { email } }),

  forgotPassword: (identifier: string) =>
    apiCall<null>({ url: "/auth/forgot-password", method: "POST", data: { identifier } }),

  resetPassword: (token: string, new_password: string) =>
    apiCall<null>({ url: "/auth/reset-password", method: "POST", data: { token, new_password } }),
};

export { api };
