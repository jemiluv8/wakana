import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Spinner } from "~/components/custom/spinner/spinner";
import { useAuth } from "~/lib/providers/auth-provider";

import { SidebarInset, SidebarProvider } from "../ui/sidebar";
import { AppSidebar } from "./app-sidebar";
import { DashboardHeader } from "./dashboard-header";

export function DashboardLayout({
  children,
  hasSessionCookie = false,
  pageTitle,
}: {
  children: ReactNode;
  hasSessionCookie?: boolean;
  pageTitle?: string;
}) {
  const { hydrated, isAuthenticated } = useAuth();
  const defaultOpen = true;

  if (!hasSessionCookie && !hydrated) {
    return <Spinner />;
  }

  if (!hasSessionCookie && !isAuthenticated) {
    return (
      <main className="flex min-h-screen flex-col items-center justify-center gap-3 px-4 text-center">
        <h1 className="text-2xl font-semibold">Not authorized</h1>
        <p className="text-sm text-muted-foreground">
          Sign in to access this page.
        </p>
        <Link
          to="/auth/login"
          className="text-sm font-medium underline underline-offset-4"
        >
          Sign in
        </Link>
      </main>
    );
  }

  return (
    <SidebarProvider defaultOpen={defaultOpen}>
      <AppSidebar />

      <SidebarInset className="min-w-0 md:m-5 md:border md:shadow-lg">
        <DashboardHeader pageTitle={pageTitle} />

        <div
          className="min-h-full md:px-5 w-full pb-8"
          style={{ minHeight: "50vh" }}
        >
          {children}
        </div>
      </SidebarInset>
    </SidebarProvider>
  );
}
