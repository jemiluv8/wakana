import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_dashboard/day/focus/$date")({
  beforeLoad: ({ params }) => {
    throw redirect({ to: "/dashboard/day/focus/$date", params });
  },
});
