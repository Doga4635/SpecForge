"use client";
import * as Dialog from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "./button";

export const Sheet = Dialog.Root;
export const SheetTrigger = Dialog.Trigger;
export function SheetContent({ children }: { children: ReactNode }) {
  return (
    <Dialog.Portal>
      <Dialog.Overlay className="fixed inset-0 z-40 bg-black/60" />
      <Dialog.Content
        aria-describedby={undefined}
        className="fixed inset-y-0 left-0 z-50 w-[min(19rem,90vw)] overflow-y-auto border-r border-sidebar-border bg-sidebar text-sidebar-foreground"
      >
        <Dialog.Title className="sr-only">Workspace navigation</Dialog.Title>
        <Dialog.Close asChild>
          <Button aria-label="Close navigation" className="absolute top-3 right-2">
            <X />
          </Button>
        </Dialog.Close>
        {children}
      </Dialog.Content>
    </Dialog.Portal>
  );
}
