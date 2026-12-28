import { Link, useNavigate } from "@tanstack/react-router";
import { format, parseISO, subDays } from "date-fns";
import startCase from "lodash/startCase";
import { CalendarIcon, Zap } from "lucide-react";
import React from "react";
import type { DateRange } from "react-day-picker";

import { useMediaQuery } from "~/hooks/use-media-query";
import {
  buildQueryForRangeQuery,
  DashboardRangeQuery,
  getSelectedPeriodLabel,
} from "~/lib/utils";

import { Button } from "../ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";
import { Popover, PopoverContent, PopoverTrigger } from "../ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../ui/select";

const Calendar = React.lazy(() =>
  import("../ui/calendar").then(({ Calendar }) => ({ default: Calendar }))
);

function preserveOrganization(url: string, organization: unknown) {
  if (typeof organization !== "string") return url;
  const [path, query = ""] = url.split("?");
  const params = new URLSearchParams(query);
  params.set("organization", organization);
  return `${path}?${params.toString()}`;
}

export function DashboardPeriodSelector({
  searchParams,
  baseUrl = "/dashboard",
}: {
  searchParams: Record<string, any>;
  baseUrl?: string;
}) {
  const now = new Date();
  const today = format(now, "yyyy-MM-dd");
  const yesterday = format(subDays(now, 1), "yyyy-MM-dd");

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <span
          className="cursor-pointer"
          style={{ borderBottom: "1px solid black", color: "#36558b" }}
        >
          {getSelectedPeriodLabel(searchParams || {})}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent className="period-date-picker w-56">
        <DropdownMenuItem
          className="cursor-pointer hover:bg-primary hover:text-white"
          asChild
        >
          <a href={`${baseUrl}?start=${today}&end=${today}`}>Today</a>
        </DropdownMenuItem>
        <DropdownMenuItem
          className="cursor-pointer hover:bg-primary hover:text-white"
          asChild
        >
          <a href={`${baseUrl}?start=${yesterday}&end=${yesterday}`}>
            Yesterday
          </a>
        </DropdownMenuItem>
        {Object.values(DashboardRangeQuery).map((query, index) => (
          <DropdownMenuItem
            className="period-date-picker cursor-pointer hover:bg-primary hover:text-white"
            key={index}
          >
            <a href={baseUrl + buildQueryForRangeQuery(query)}>
              {startCase(query)}
            </a>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function DashboardPeriodSelectorV2({
  searchParams,
  baseUrl = "/dashboard",
  showToday = true,
  reportingToday,
  timeZone,
  dayBaseUrl,
}: {
  searchParams: Record<string, any>;
  baseUrl?: string;
  showToday?: boolean;
  timeZone?: string;
  reportingToday?: string;
  dayBaseUrl?: string;
}) {
  const navigate = useNavigate();
  const isMobile = useMediaQuery("(max-width: 639px)");
  const today = new Date();
  const parts =
    timeZone && timeZone !== "Local"
      ? new Intl.DateTimeFormat("en", {
          timeZone,
          year: "numeric",
          month: "2-digit",
          day: "2-digit",
        }).formatToParts(today)
      : [];
  const now = reportingToday
    ? parseISO(reportingToday)
    : parts.length
      ? parseISO(
          ["year", "month", "day"]
            .map((type) => parts.find((part) => part.type === type)?.value)
            .join("-")
        )
      : today;
  const singleDayUrl = (date: string) => {
    if (dayBaseUrl) return `${dayBaseUrl}/${date}`;
    if (baseUrl === "/dashboard" && !searchParams.organization) {
      return `${baseUrl}/day/${date}`;
    }
    return preserveOrganization(
      `${baseUrl}?start=${date}&end=${date}`,
      searchParams.organization
    );
  };
  const linkToToday = singleDayUrl(format(now, "yyyy-MM-dd"));
  const linkToYesterday = singleDayUrl(format(subDays(now, 1), "yyyy-MM-dd"));
  const [dateRange, setDateRange] = React.useState<DateRange | undefined>(
    undefined
  );
  const [calendarOpen, setCalendarOpen] = React.useState(false);

  const applyFilter = React.useCallback(() => {
    if (dateRange && dateRange.to && dateRange.from) {
      const start = format(dateRange.from, "yyyy-MM-dd");
      const end = format(dateRange.to, "yyyy-MM-dd");
      const route = preserveOrganization(
        `${baseUrl}?start=${start}&end=${end}`,
        searchParams.organization
      );
      setCalendarOpen(false);
      navigate({ to: route });
    }
  }, [dateRange, navigate, baseUrl, searchParams.organization]);

  return (
    <div className="flex items-center justify-end gap-2">
      {showToday && (
        <Button asChild variant="outline" className="h-11 gap-2 px-3 sm:h-9">
          <Link to={linkToToday}>
            <Zap aria-hidden="true" />
            Today
          </Link>
        </Button>
      )}
      <Select
        onValueChange={(value: string) => {
          window.location.href = value;
        }}
      >
        <SelectTrigger
          aria-label="Date range"
          className="min-w-0 px-3 capitalize data-[size=default]:h-11 sm:data-[size=default]:h-9 [&_[data-slot=select-value]]:block [&_[data-slot=select-value]]:truncate"
        >
          <SelectValue
            placeholder={getSelectedPeriodLabel(searchParams || {})}
          />
        </SelectTrigger>
        <SelectContent position="popper" align="end">
          {Object.values(DashboardRangeQuery).map((query, index) => (
            <SelectItem
              key={index}
              value={preserveOrganization(
                baseUrl + buildQueryForRangeQuery(query, now),
                searchParams.organization
              )}
              className="cursor-pointer"
            >
              {startCase(query)}
            </SelectItem>
          ))}
          {showToday && (
            <>
              <SelectItem
                className="cursor-pointer"
                key="today"
                value={linkToToday}
              >
                Today
              </SelectItem>
              <SelectItem
                className="cursor-pointer"
                key="yesterday"
                value={linkToYesterday}
              >
                Yesterday
              </SelectItem>
            </>
          )}
        </SelectContent>
      </Select>
      <Popover modal open={calendarOpen} onOpenChange={setCalendarOpen}>
        <PopoverTrigger asChild>
          <Button
            variant="outline"
            aria-label="Choose custom dates"
            className="size-11 px-0 sm:h-9 sm:w-auto sm:px-3"
          >
            <CalendarIcon aria-hidden="true" className="opacity-80" />
            {dateRange?.from ? (
              <span className="hidden sm:inline">
                {format(dateRange.from, "LLL dd, y")}
                {dateRange.to && ` – ${format(dateRange.to, "LLL dd, y")}`}
              </span>
            ) : null}
          </Button>
        </PopoverTrigger>
        <PopoverContent
          className="w-max max-w-[calc(100vw-1.5rem)] gap-1 p-2"
          align="end"
        >
          <React.Suspense
            fallback={
              <div className="h-64 w-56" role="status">
                Loading calendar…
              </div>
            }
          >
            <Calendar
              mode="range"
              selected={dateRange}
              onSelect={setDateRange}
              disabled={{ after: new Date() }}
              numberOfMonths={isMobile ? 1 : 2}
            />
          </React.Suspense>
          <div className="px-2 pb-1">
            <Button
              onClick={applyFilter}
              className="h-10 w-full"
              size="sm"
              disabled={!dateRange?.from || !dateRange.to}
            >
              Apply
            </Button>
          </div>
        </PopoverContent>
      </Popover>
    </div>
  );
}
