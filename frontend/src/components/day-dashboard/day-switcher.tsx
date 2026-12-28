import { Link } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight } from "lucide-react";

import { Button } from "~/components/ui/button";
import { formatDayDuration, formatDayLabel } from "~/lib/dashboard/day";

function shiftDate(date: string, days: number) {
  const value = new Date(`${date}T00:00:00Z`);
  value.setUTCDate(value.getUTCDate() + days);
  return value.toISOString().slice(0, 10);
}

export type MemberDayParams = { organizationId: string; memberId: string };

export function DaySwitcher({
  date,
  totalSeconds,
  canGoNext,
  to,
  compact = false,
  member,
}: {
  date: string;
  totalSeconds: number;
  canGoNext: boolean;
  to: "/dashboard/day/$date" | "/dashboard/day/focus/$date";
  compact?: boolean;
  member?: MemberDayParams;
}) {
  const dayLabel = formatDayLabel(date);
  const dayLink = (days: number) => {
    const shifted = shiftDate(date, days);
    if (member) {
      return {
        to: "/dashboard/organization/$organizationId/$memberId/day/$date",
        params: { ...member, date: shifted },
        search: {
          view: to === "/dashboard/day/focus/$date" ? "focus" : undefined,
        },
      } as const;
    }
    return { to, params: { date: shifted } };
  };

  return (
    <div className="flex min-w-0 items-center gap-2 sm:gap-3">
      <Button
        asChild
        variant="outline"
        size="icon-sm"
        className="shrink-0 rounded-full"
      >
        <Link {...dayLink(-1)} aria-label="Previous day">
          <ChevronLeft />
        </Link>
      </Button>
      <div
        className={
          compact
            ? "flex min-w-0 items-baseline gap-x-1 whitespace-nowrap sm:gap-x-2"
            : "flex flex-wrap items-baseline gap-x-2"
        }
      >
        <span
          className={
            compact
              ? "shrink-0 font-default text-base tabular-nums sm:text-2xl"
              : "font-default text-xl tabular-nums sm:text-2xl"
          }
        >
          {formatDayDuration(totalSeconds)}
        </span>
        <span
          className={
            compact
              ? "hidden shrink-0 text-xs text-muted-foreground sm:inline"
              : "text-xs text-muted-foreground"
          }
        >
          on
        </span>
        <h1
          className={
            compact
              ? "truncate text-xs font-medium text-foreground sm:text-base"
              : "font-medium text-foreground"
          }
        >
          <time dateTime={date} title={compact ? dayLabel : undefined}>
            {compact ? (
              <>
                <span className="sr-only sm:not-sr-only">{dayLabel}</span>
                <span aria-hidden="true" className="sm:hidden">
                  {formatDayLabel(date, "compact")}
                </span>
              </>
            ) : (
              dayLabel
            )}
          </time>
        </h1>
      </div>
      {canGoNext ? (
        <Button
          asChild
          variant="outline"
          size="icon-sm"
          className="shrink-0 rounded-full"
        >
          <Link {...dayLink(1)} aria-label="Next day">
            <ChevronRight />
          </Link>
        </Button>
      ) : (
        <Button
          variant="outline"
          size="icon-sm"
          className="shrink-0 rounded-full"
          disabled
          aria-label="Next day"
        >
          <ChevronRight />
        </Button>
      )}
    </div>
  );
}
