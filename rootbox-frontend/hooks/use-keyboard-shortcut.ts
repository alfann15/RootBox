"use client";

import { useEffect, useRef } from "react";

interface ShortcutOptions {
  key: string;
  ctrl?: boolean;
  shift?: boolean;
  alt?: boolean;
  meta?: boolean;
  /** Auto-detect Ctrl di Win/Linux & Cmd di Mac */
  ctrlOrMeta?: boolean;
  /** Cegah default browser action */
  preventDefault?: boolean;
  /** Skip kalau user lagi ngetik di input/textarea */
  skipInputs?: boolean;
}

/**
 * Register keyboard shortcut global.
 *
 * @example
 * useKeyboardShortcut({ key: "k", ctrlOrMeta: true }, () => openSearch());
 * useKeyboardShortcut({ key: "Escape" }, () => closeModal());
 */
export function useKeyboardShortcut(
  options: ShortcutOptions,
  handler: (e: KeyboardEvent) => void
) {
  // Pakai ref untuk handler agar tidak stale closure
  const handlerRef = useRef(handler);
  useEffect(() => {
    handlerRef.current = handler;
  }, [handler]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      // Skip kalau lagi ngetik di input/textarea/contenteditable
      if (options.skipInputs !== false) {
        const target = e.target as HTMLElement | null;
        const tag = target?.tagName?.toLowerCase();
        if (
          tag === "input" ||
          tag === "textarea" ||
          target?.isContentEditable
        ) {
          // Tetap allow kombinasi Ctrl/Cmd (Ctrl+K, Ctrl+A masih jalan)
          if (!options.ctrl && !options.meta && !options.ctrlOrMeta) {
            return;
          }
        }
      }

      // Match key
      if (e.key.toLowerCase() !== options.key.toLowerCase()) return;

      // Match modifiers
      if (options.ctrlOrMeta) {
        if (!e.ctrlKey && !e.metaKey) return;
      } else {
        if (options.ctrl !== undefined && e.ctrlKey !== options.ctrl) return;
        if (options.meta !== undefined && e.metaKey !== options.meta) return;
      }
      if (options.shift !== undefined && e.shiftKey !== options.shift) return;
      if (options.alt !== undefined && e.altKey !== options.alt) return;

      if (options.preventDefault !== false) {
        e.preventDefault();
      }
      handlerRef.current(e);
    };

    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [
    options.key,
    options.ctrl,
    options.shift,
    options.alt,
    options.meta,
    options.ctrlOrMeta,
  ]);
}
