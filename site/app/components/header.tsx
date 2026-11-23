"use client";

import type * as React from "react";
import { useState } from "react";
import Link from "next/link";
import { ChevronDown, Menu } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { Logo } from "@/app/components/logo";
import { ThemeToggle } from "@/app/components/theme-toggle";

const productLinks = [
  { label: "Delivery lifecycle", href: "#lifecycle" },
  { label: "Delivery pipeline", href: "#pipeline" },
  { label: "Security & observability", href: "#security" },
  { label: "Integrate", href: "#integrate" },
];

const navLinks = [
  { label: "Docs", href: "#integrate" },
  { label: "Blog", href: "#blog" },
];

const allLinks = [...productLinks, ...navLinks];

function GitHubIcon(props: React.SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" {...props}>
      <path d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12z" />
    </svg>
  );
}

export function Header() {

  return (
    <header className="sticky top-0 z-50 border-b border-border bg-background/85 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-[1152px] items-center justify-between px-3">
          <Link href="/" className="flex items-center gap-2.5">
            <Logo className="size-8" />
            <span className="text-[15px] font-semibold tracking-tight">
              Cove
            </span>
          </Link>

          <nav className="absolute left-1/2 hidden -translate-x-1/2 items-center gap-1 lg:flex">
            <DropdownMenu>
              <DropdownMenuTrigger className="flex items-center gap-1 rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 outline-none">
                Product
                <ChevronDown className="size-3.5" />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="center" className="w-60">
                {productLinks.map((link) => (
                  <DropdownMenuItem
                    key={link.href}
                    render={<Link href={link.href} />}
                  >
                    {link.label}
                  </DropdownMenuItem>
                ))}
              </DropdownMenuContent>
            </DropdownMenu>
            {navLinks.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:text-foreground"
              >
                {link.label}
              </Link>
            ))}
          </nav>

          <div className="flex items-center gap-2">
            <a
              href="https://github.com/cove/cove"
              target="_blank"
              rel="noreferrer"
              aria-label="Cove on GitHub"
              className="hidden size-9 items-center justify-center rounded-md text-muted-foreground transition-colors hover:text-foreground md:flex"
            >
              <GitHubIcon className="size-4" />
            </a>
            <ThemeToggle />
            <Link
              href="#integrate"
              className={buttonVariants({ variant: "pill", size: "lg" })}
            >
              Get started
            </Link>
            <Sheet>
              <SheetTrigger
                aria-label="Open menu"
                className="flex size-9 items-center justify-center rounded-md text-muted-foreground transition-colors hover:text-foreground lg:hidden"
              >
                <Menu className="size-4" />
              </SheetTrigger>
              <SheetContent side="right" className="w-80 gap-0">
                <SheetHeader className="border-b border-border">
                  <SheetTitle>
                    <span className="flex items-center gap-2.5">
                      <Logo className="size-7" />
                      Cove
                    </span>
                  </SheetTitle>
                  <SheetDescription className="sr-only">
                    Navigation menu
                  </SheetDescription>
                </SheetHeader>
                <nav className="flex flex-col gap-1 p-4">
                  {allLinks.map((link, i) => (
                    <Link
                      key={`${link.label}-${link.href}-${i}`}
                      href={link.href}
                      className="rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                    >
                      {link.label}
                    </Link>
                  ))}
                </nav>
                <div className="mt-auto flex flex-col gap-2 border-t border-border p-4">
                  <Link
                    href="#integrate"
                    className={buttonVariants({ variant: "pill" })}
                  >
                    Get started
                  </Link>
                  <a
                    href="https://github.com/cove/cove"
                    target="_blank"
                    rel="noreferrer"
                    className={buttonVariants({ variant: "outline-pill" })}
                  >
                    GitHub
                  </a>
                </div>
              </SheetContent>
            </Sheet>
          </div>
        </div>
      </header>
  );
}
