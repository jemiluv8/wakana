import { Link } from "@tanstack/react-router";
import { Menu, X } from "lucide-react";
import React from "react";

import { Button } from "~/components/ui/button";

import { NavItems } from "../fragments/sections/components/nav-items";

export function OverlayNav() {
  const [isOpen, setIsOpen] = React.useState(false);

  return (
    <div className="relative md:hidden">
      <Button
        variant="outline"
        size="icon"
        onClick={() => setIsOpen(!isOpen)}
        aria-label="Toggle menu"
      >
        {isOpen ? <X className="size-5" /> : <Menu className="size-5" />}
      </Button>
      {isOpen && (
        <div className="fixed inset-0 z-50 bg-background/80 backdrop-blur-sm">
          <div className="main-bg fixed inset-y-0 left-0 z-50 size-full max-w-xs p-6 shadow-lg">
            <Button
              variant="ghost"
              size="icon"
              className="absolute right-4 top-4"
              onClick={() => setIsOpen(false)}
            >
              <X className="size-5" />
              <span className="sr-only">Close</span>
            </Button>
            <div className="mt-8">
              <NavItems onNavigate={() => setIsOpen(false)} />
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export function PublicMobileHeader() {
  return (
    <div className="flex align-middle md:hidden">
      <header className="flex w-full items-center justify-between p-4 align-middle">
        <Link to="/">
          <img
            src={"/white-icon.svg"}
            alt="Logo"
            width={80}
            height={56}
            className="logo-icon-white"
          />
        </Link>
        <OverlayNav />
      </header>
    </div>
  );
}
