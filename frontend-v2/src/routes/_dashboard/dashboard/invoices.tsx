import { createFileRoute, Outlet } from "@tanstack/react-router";

export const Route = createFileRoute("/_dashboard/dashboard/invoices")({
  head: () => ({
    meta: [
      { title: "Invoices" },
      {
        name: "description",
        content:
          "Wakana invoices, create and track invoices for billable hours.",
      },
    ],
  }),
  component: Outlet,
});
