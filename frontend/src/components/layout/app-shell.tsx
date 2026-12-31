"use client";

import { ChevronRight, Menu, Moon, PanelLeft, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { useEffect, useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetTrigger } from "@/components/ui/sheet";
import { Navigation } from "./navigation";

export function AppShell({ children }: { children: ReactNode }) {
  const [collapsed, setCollapsed] = useState(false);
  const [open, setOpen] = useState(false);
  const { resolvedTheme, setTheme } = useTheme();

  useEffect(() => {
    const desktop = window.matchMedia("(min-width: 64rem)");
    const closeDrawer = () => {
      if (desktop.matches) setOpen(false);
    };
    desktop.addEventListener("change", closeDrawer);
    return () => desktop.removeEventListener("change", closeDrawer);
  }, []);

  return (
    <div className="min-h-dvh lg:flex">
      <a
        href="#content"
        className="fixed top-2 left-2 z-50 -translate-y-20 rounded-md bg-popover p-3 text-popover-foreground focus:translate-y-0"
      >
        Skip to content
      </a>
      <aside
        id="sidebar"
        data-collapsed={collapsed}
        className="group sticky top-0 hidden h-dvh w-62 shrink-0 overflow-y-auto border-r border-sidebar-border bg-sidebar text-sidebar-foreground lg:block data-[collapsed=true]:w-20"
      >
        <Navigation />
      </aside>
      <div className="min-w-0 flex-1">
        <header className="flex h-17 items-center gap-2 border-b px-3 text-sm sm:px-6">
          <Button
            className="hidden lg:inline-flex"
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            aria-controls="sidebar"
            aria-expanded={!collapsed}
            onClick={() => setCollapsed(!collapsed)}
          >
            <PanelLeft />
          </Button>
          <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger asChild>
              <Button className="lg:hidden" aria-label="Open navigation">
                <Menu />
              </Button>
            </SheetTrigger>
            <SheetContent>
              <Navigation onNavigate={() => setOpen(false)} />
            </SheetContent>
          </Sheet>
          <div className="mr-3 hidden h-5 w-px bg-border sm:block" />
          <span className="text-muted-foreground">Workspace</span>
          <ChevronRight aria-hidden="true" className="size-3.5 text-muted-foreground" />
          <span className="font-medium">Overview</span>
          <Button
            className="ml-auto"
            onClick={() => setTheme(resolvedTheme === "light" ? "dark" : "light")}
          >
            <Sun className="hidden dark:block" />
            <Moon className="dark:hidden" />
            <span className="sr-only">
              <span className="hidden dark:inline">Switch to light theme</span>
              <span className="dark:hidden">Switch to dark theme</span>
            </span>
          </Button>
        </header>
        <main
          id="content"
          tabIndex={-1}
          className="mx-auto max-w-[1176px] px-5 py-8 sm:px-9 sm:py-11 xl:px-14"
        >
          {children}
        </main>
      </div>
    </div>
  );
}
