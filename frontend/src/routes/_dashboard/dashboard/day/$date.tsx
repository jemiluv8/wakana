import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";

import { Spinner } from "~/components/custom/spinner/spinner";
import TimeTrackingVisualization from "~/components/day-dashboard/day";
import { dayCard } from "~/components/day-dashboard/day-card";
import { DaySwitcher } from "~/components/day-dashboard/day-switcher";
import { apiFetch } from "~/lib/api";
import { todayInTimezone } from "~/lib/dashboard/day";
import { useAuth } from "~/lib/providers/auth-provider";
import type { DurationData } from "~/types";

export const Route = createFileRoute("/_dashboard/dashboard/day/$date")({
  component: DayPage,
});

function DayPage() {
  const { date } = Route.useParams();
  const { hydrated, token, user } = useAuth();

  const query = useQuery({
    queryKey: ["day", user?.id ?? null, date],
    queryFn: () =>
      apiFetch<DurationData>(
        `/v1/users/current/durations?${new URLSearchParams({ date })}`,
      ),
    enabled: hydrated && Boolean(token && user),
  });

  if (!hydrated || query.isLoading) {
    return <Spinner />;
  }

  if (query.isError || !query.data) {
    return (
      <h3 className="text-center text-red-500">
        Error fetching dashboard stats
      </h3>
    );
  }

  const totalSeconds = query.data.data.reduce(
    (total, entry) => total + entry.duration,
    0,
  );

  return (
    <div className="w-full min-w-0 space-y-6 px-4 py-5">
      <section
        aria-label="Day activity date"
        className="flex flex-wrap items-center justify-between gap-4"
      >
        <DaySwitcher
          date={date}
          totalSeconds={totalSeconds}
          canGoNext={date < todayInTimezone(query.data.timezone)}
          to="/dashboard/day/$date"
        />
        <Link
          to="/dashboard/day/focus/$date"
          params={{ date }}
          className="text-sm text-primary underline-offset-4 hover:underline"
        >
          Focus
        </Link>
      </section>
      <article className={dayCard}>
        <TimeTrackingVisualization data={query.data} />
      </article>
    </div>
  );
}
