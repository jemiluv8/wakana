import { createFileRoute } from "@tanstack/react-router";

import { Spinner } from "~/components/custom/spinner/spinner";
import { Insights } from "~/components/dashboard/insights";
import { getInsights } from "~/lib/dashboard/insights.functions";

export const Route = createFileRoute("/_dashboard/insights")({
  loader: () => getInsights(),
  gcTime: 0,
  headers: () => ({ "Cache-Control": "no-store" }),
  head: () => ({ meta: [{ title: "Insights | Wakana" }] }),
  component: InsightsPage,
  pendingComponent: Spinner,
});

function InsightsPage() {
  return <Insights activity={Route.useLoaderData()} />;
}
