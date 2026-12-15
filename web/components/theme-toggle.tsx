"use client";

import { useLayoutEffect } from "react";

const buttonClass =
  "inline-flex size-9 items-center justify-center rounded-md border border-zinc-300 bg-zinc-100 text-zinc-900 hover:bg-zinc-200 dark:border-zinc-700 dark:bg-zinc-800 dark:text-white dark:hover:bg-zinc-700";

export default function ThemeToggle() {
  // Re-apply after React resets <html> on the dev StrictMode remount. No-op in production.
  useLayoutEffect(() => {
    let theme: string | null = null;
    try {
      theme = localStorage.theme ?? null;
    } catch {
      // localStorage unavailable; fall through to the system preference
    }
    if (theme !== "light" && theme !== "dark") {
      theme = window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";
    }
    document.documentElement.setAttribute("data-theme", theme);
  }, []);

  function toggle() {
    const next =
      document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", next);
    try {
      localStorage.theme = next;
    } catch {
      // theme still applies for this session
    }
  }

  return (
    <button
      type="button"
      onClick={toggle}
      className={buttonClass}
      aria-label="Toggle color theme"
      title="Toggle color theme"
    >
      {/* shown in dark mode: click switches to light */}
      <svg
        className="hidden dark:block"
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        <circle cx="12" cy="12" r="4" />
        <path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41" />
      </svg>

      {/* shown in light mode: click switches to dark */}
      <svg
        className="block dark:hidden"
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
      </svg>
    </button>
  );
}
