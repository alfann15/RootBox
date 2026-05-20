"use client";

import { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import {
  CheckCircle2Icon,
  AlertCircleIcon,
  Loader2Icon,
} from "lucide-react";
import { authApi } from "@/lib/api/auth";
import { extractErrorMessage } from "@/lib/api/client";

export default function VerifyEmailPage() {
  return (
    <Suspense fallback={<LoadingState />}>
      <VerifyEmailContent />
    </Suspense>
  );
}

function LoadingState() {
  return (
    <div className="rounded-2xl bg-white p-8 text-center shadow-xl dark:bg-gray-800">
      <Loader2Icon className="mx-auto h-8 w-8 animate-spin text-blue-500" />
    </div>
  );
}

function VerifyEmailContent() {
  const params = useSearchParams();
  const token = params.get("token") || "";
  const [status, setStatus] = useState<"loading" | "success" | "error">(
    "loading"
  );
  const [message, setMessage] = useState("Verifying your email...");

  useEffect(() => {
    if (!token) {
      setStatus("error");
      setMessage("Verification token is missing");
      return;
    }
    authApi
      .verifyEmail(token)
      .then(() => {
        setStatus("success");
        setMessage("Your email has been verified. You can now log in.");
      })
      .catch((err) => {
        setStatus("error");
        setMessage(extractErrorMessage(err));
      });
  }, [token]);

  return (
    <div className="rounded-2xl bg-white p-8 text-center shadow-xl dark:bg-gray-800">
      {status === "loading" && (
        <Loader2Icon className="mx-auto mb-4 h-12 w-12 animate-spin text-blue-500" />
      )}
      {status === "success" && (
        <CheckCircle2Icon className="mx-auto mb-4 h-12 w-12 text-green-500" />
      )}
      {status === "error" && (
        <AlertCircleIcon className="mx-auto mb-4 h-12 w-12 text-red-500" />
      )}

      <h2 className="mb-2 text-xl font-bold text-gray-900 dark:text-white">
        {status === "loading" && "Verifying..."}
        {status === "success" && "Email Verified!"}
        {status === "error" && "Verification Failed"}
      </h2>

      <p className="mb-6 text-sm text-gray-500 dark:text-gray-400">{message}</p>

      {status !== "loading" && (
        <Link
          href="/login"
          className="inline-block rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-blue-700"
        >
          Continue to Login
        </Link>
      )}
    </div>
  );
}
