import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_public/policy")({
  beforeLoad: () => {
    throw redirect({ to: "/privacy" });
  },
});
