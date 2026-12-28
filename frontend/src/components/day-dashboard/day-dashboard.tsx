import { Link } from "@tanstack/react-router";

import { todayInTimezone } from "~/lib/dashboard/day";
import type { DurationData } from "~/types";

import TimeTrackingVisualization from "./day";
import { dayCard } from "./day-card";
import { DaySwitcher, type MemberDayParams } from "./day-switcher";

export function DayDashboard({
  date,
  data,
  member,
}: {
  date: string;
  data: DurationData;
  member?: MemberDayParams;
}) {
  const totalSeconds = data.data.reduce(
    (total, entry) => total + entry.duration,
    0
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
          canGoNext={date < todayInTimezone(data.timezone)}
          to="/dashboard/day/$date"
          member={member}
        />
        <Link
          {...(member
            ? ({
                to: "/dashboard/organization/$organizationId/$memberId/day/$date",
                params: { ...member, date },
                search: { view: "focus" },
              } as const)
            : { to: "/dashboard/day/focus/$date", params: { date } })}
          className="text-sm text-primary underline-offset-4 hover:underline"
        >
          Focus
        </Link>
      </section>
      <article className={dayCard}>
        <TimeTrackingVisualization data={data} />
      </article>
    </div>
  );
}
