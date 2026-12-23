import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Spinner } from "~/components/custom/spinner/spinner";
import { useAuth } from "~/lib/providers/auth-provider";

import { SidebarInset, SidebarProvider } from "../ui/sidebar";
import { DashboardHeader } from "./dashboard-header";
import { AppSidebar } from "./app-sidebar";

export function DashboardLayout({
  children,
  serverAuthenticated = false,
}: {
  children: ReactNode;
  serverAuthenticated?: boolean;
}) {
  const { hydrated, isAuthenticated } = useAuth();
  const defaultOpen = true;

  if (!hydrated && !serverAuthenticated) {
    return <Spinner />;
  }

  if (hydrated && !isAuthenticated) {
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

      <SidebarInset className="shadow-lg border m-5">
        <DashboardHeader />

        <main
          className="min-h-full md:px-5 w-full pb-8"
          style={{ minHeight: "50vh" }}
        >
          {children}
        </main>
      </SidebarInset>
    </SidebarProvider>
  );
}
