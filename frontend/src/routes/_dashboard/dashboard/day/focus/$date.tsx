import { createFileRoute, notFound } from "@tanstack/react-router";
import { z } from "zod";

import { Spinner } from "~/components/custom/spinner/spinner";
import { FocusDashboard } from "~/components/day-dashboard/focus-dashboard";
import { getFocusDay } from "~/lib/dashboard/focus.functions";

export const Route = createFileRoute("/_dashboard/dashboard/day/focus/$date")({
  loader: ({ params: { date }, abortController }) => {
    if (!z.iso.date().safeParse(date).success) throw notFound();
    return getFocusDay({ data: date, signal: abortController.signal });
  },
  pendingComponent: Spinner,
  component: FocusDayPage,
});

function FocusDayPage() {
  const { date } = Route.useParams();
  const data = Route.useLoaderData();

  return <FocusDashboard key={date} date={date} data={data} />;
}
