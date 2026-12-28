import { useQuery } from "@tanstack/react-query";
import { eachDayOfInterval, format, parseISO } from "date-fns";
import { CircleQuestionMarkIcon } from "lucide-react";
import type { ReactNode } from "react";
import {
  Bar,
  BarChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip as ChartTooltip,
  XAxis,
  YAxis,
} from "recharts";

import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "~/components/ui/tooltip";
import { formatDayLabel } from "~/lib/dashboard/day";
import type {
  DailyLineChangesRange,
  LineChanges,
} from "~/lib/dashboard/insights.functions";
import { dailyLineChangesQueryOptions } from "~/lib/dashboard/workspace-queries";

const series = [
  {
    key: "human_additions",
    name: "Human Additions",
    author: "human",
    color: "#16a34a",
  },
  {
    key: "human_deletions",
    name: "Human Deletions",
    author: "human",
    color: "#dc2626",
  },
  {
    key: "ai_additions",
    name: "AI Additions",
    author: "ai",
    color: "#86efac",
  },
  {
    key: "ai_deletions",
    name: "AI Deletions",
    author: "ai",
    color: "#fca5a5",
  },
] satisfies {
  key: keyof LineChanges;
  name: string;
  author: string;
  color: string;
}[];

const formatCount = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 0,
});
const axisTick = { fill: "var(--muted-foreground)", fontSize: 12 };
const axisLine = { stroke: "var(--muted-foreground)" };

export function DailyLineChangesChart({
  range,
  lineChanges,
  children,
}: {
  range: DailyLineChangesRange;
  lineChanges?: Record<string, LineChanges>;
  children?: ReactNode;
}) {
  const query = useQuery({
    ...dailyLineChangesQueryOptions(range),
    enabled: lineChanges === undefined,
  });
  const data = lineChanges ?? query.data;
  const isPending = lineChanges === undefined && query.isPending;
  const isError = lineChanges === undefined && query.isError;
  const days = data
    ? eachDayOfInterval({
        start: parseISO(range.start),
        end: parseISO(range.end),
      }).map((day) => {
        const date = format(day, "yyyy-MM-dd");
        const changes = data[date];
        return {
          date,
          human_additions: changes?.human_additions ?? 0,
          human_deletions: -(changes?.human_deletions ?? 0),
          ai_additions: changes?.ai_additions ?? 0,
          ai_deletions: -(changes?.ai_deletions ?? 0),
        };
      })
    : [];
  const hasChanges = days.some((day) =>
    series.some(({ key }) => day[key] !== 0)
  );

  return (
    <Card size="sm" className="min-w-0 rounded-2xl bg-muted/50 shadow-sm">
      <CardHeader>
        <CardTitle className="flex items-center gap-3">
          <h2 className="text-lg font-semibold sm:text-xl">
            AI vs Human by Day
          </h2>
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger asChild>
                <button
                  type="button"
                  className="rounded-full text-muted-foreground hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2"
                  aria-label="About the daily line changes chart"
                >
                  <CircleQuestionMarkIcon className="size-4" aria-hidden />
                </button>
              </TooltipTrigger>
              <TooltipContent>
                Lines added appear above zero. Lines deleted appear below zero.
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </CardTitle>
      </CardHeader>
      <CardContent>
        {hasChanges ? (
          <div className="h-44 min-w-0 sm:h-52 lg:h-56">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={days}
                stackOffset="sign"
                barGap={0}
                maxBarSize={40}
                margin={{ top: 6, right: 10, bottom: 0, left: 0 }}
                aria-label="Daily lines added and deleted by humans and AI"
              >
                <XAxis
                  dataKey="date"
                  tickFormatter={(date: string) =>
                    format(parseISO(date), "MMM d")
                  }
                  tick={axisTick}
                  axisLine={axisLine}
                  tickLine={axisLine}
                  minTickGap={12}
                />
                <YAxis
                  width={48}
                  allowDecimals={false}
                  domain={["auto", "auto"]}
                  tickFormatter={(value: number) => formatCount.format(value)}
                  tick={axisTick}
                  axisLine={axisLine}
                  tickLine={axisLine}
                />
                <ReferenceLine y={0} stroke="var(--border)" />
                <ChartTooltip
                  cursor={{ fill: "var(--muted)", opacity: 0.5 }}
                  labelFormatter={(date) => formatDayLabel(String(date))}
                  formatter={(value) =>
                    formatCount.format(Math.abs(Number(value)))
                  }
                  contentStyle={{
                    backgroundColor: "var(--popover)",
                    borderColor: "var(--border)",
                    borderRadius: "0.5rem",
                  }}
                  labelStyle={{ color: "var(--popover-foreground)" }}
                  itemStyle={{ color: "var(--popover-foreground)" }}
                />
                {series.map(({ key, name, author, color }) => (
                  <Bar
                    key={key}
                    name={name}
                    dataKey={key}
                    stackId={author}
                    fill={color}
                    isAnimationActive={false}
                  />
                ))}
              </BarChart>
            </ResponsiveContainer>
          </div>
        ) : (
          <p className="text-sm text-muted-foreground" role="status">
            {isPending
              ? "Loading line changes…"
              : isError
                ? "Could not load line changes."
                : "No line changes recorded in this period."}
          </p>
        )}
        <ul
          aria-label="Line changes legend"
          className="mt-2 flex flex-wrap justify-center gap-x-4 gap-y-1.5 text-xs text-muted-foreground sm:text-sm"
        >
          {series.map(({ key, name, color }) => (
            <li key={key} className="flex items-center gap-2">
              <span
                aria-hidden
                className="size-3 shrink-0"
                style={{ backgroundColor: color }}
              />
              {name}
            </li>
          ))}
        </ul>
      </CardContent>
      {children}
    </Card>
  );
}
