import { Link } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight } from "lucide-react";

import { Button } from "~/components/ui/button";
import { formatDayDuration, formatDayLabel } from "~/lib/dashboard/day";

function shiftDate(date: string, days: number) {
  const value = new Date(`${date}T00:00:00Z`);
  value.setUTCDate(value.getUTCDate() + days);
  return value.toISOString().slice(0, 10);
}

export function DaySwitcher({
  date,
  totalSeconds,
  canGoNext,
  to,
}: {
  date: string;
  totalSeconds: number;
  canGoNext: boolean;
  to: "/dashboard/day/$date" | "/dashboard/day/focus/$date";
}) {
  return (
    <div className="flex min-w-0 items-center gap-2 sm:gap-3">
      <Button
        asChild
        variant="outline"
        size="icon-sm"
        className="shrink-0 rounded-full"
      >
        <Link
          to={to}
          params={{ date: shiftDate(date, -1) }}
          aria-label="Previous day"
        >
          <ChevronLeft />
        </Link>
      </Button>
      <div className="flex flex-wrap items-baseline gap-x-2">
        <span className="font-default text-xl tabular-nums sm:text-2xl">
          {formatDayDuration(totalSeconds)}
        </span>
        <span className="text-xs text-muted-foreground">on</span>
        <h1 className="font-medium text-foreground">
          <time dateTime={date}>{formatDayLabel(date)}</time>
        </h1>
      </div>
      {canGoNext ? (
        <Button
          asChild
          variant="outline"
          size="icon-sm"
          className="shrink-0 rounded-full"
        >
          <Link
            to={to}
            params={{ date: shiftDate(date, 1) }}
            aria-label="Next day"
          >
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
