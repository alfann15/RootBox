"use client";

import { useEffect } from "react";

const APP_NAME = "RootBox";

/**
 * Set document.title dengan format "{title} — {APP_NAME}".
 * Pass empty string untuk pakai cuma APP_NAME.
 */
export function usePageTitle(title: string) {
  useEffect(() => {
    if (title) {
      document.title = `${title} — ${APP_NAME}`;
    } else {
      document.title = APP_NAME;
    }
  }, [title]);
}
