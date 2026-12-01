"use client"

import { Moon, Sun } from "lucide-react"
import { useSyncExternalStore } from "react"
import { cn } from "@cove/ui/lib/utils"

const STORAGE_KEY = "cove-theme"
const CHANGE_EVENT = "cove-theme-change"

type Theme = "dark" | "light"

function subscribe(onChange: () => void) {
  window.addEventListener(CHANGE_EVENT, onChange)
  return () => window.removeEventListener(CHANGE_EVENT, onChange)
}

function getSnapshot(): Theme {
  return document.documentElement.classList.contains("dark") ? "dark" : "light"
}

// The theme script has already applied the stored theme before paint, so the
// server snapshot matches what the document asks for until hydration.
function getServerSnapshot(): Theme {
  return "dark"
}

export function ThemeToggle({ className }: { className?: string }) {
  const theme = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot)

  function toggle() {
    const next: Theme = theme === "dark" ? "light" : "dark"
    const root = document.documentElement
    root.classList.toggle("dark", next === "dark")
    root.style.colorScheme = next
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      // Ignore storage failures (private mode); the class still applies.
    }
    window.dispatchEvent(new Event(CHANGE_EVENT))
  }

  const Icon = theme === "dark" ? Sun : Moon

  return (
    <button
      type="button"
      onClick={toggle}
      aria-label={theme === "dark" ? "Switch to light theme" : "Switch to dark theme"}
      title={theme === "dark" ? "Switch to light theme" : "Switch to dark theme"}
      className={cn(
        "grid size-7 shrink-0 place-items-center rounded-[6px] text-muted-foreground transition-colors hover:bg-raised hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
        className,
      )}
    >
      <Icon className="size-3.5" />
    </button>
  )
}
