import { Clock, Code, GitBranch } from "lucide-react";

import { cn, convertSecondsToHoursAndMinutes } from "~/lib/utils";
import { SummariesApiResponse } from "~/types";

import { Card, CardContent } from "../ui/card";
import { DashboardPeriodSelectorV2 } from "./dashboard-period-selector";

export type DashboardStatsMetric = {
  label: string;
  value: string;
  detail: string;
  average?: string;
  footer?: string;
};

export default function DashboardStatsSummary({
  data,
  searchParams,
  baseUrl,
  timeZone,
  dayBaseUrl,
}: {
  data: SummariesApiResponse;
  searchParams: Record<string, any>;
  baseUrl?: string;
  timeZone?: string;
  dayBaseUrl?: string;
}) {
  const activeCodingTime =
    data.cumulative_total.seconds * (data.write_percentage / 100);

  const formattedActiveCodingTime =
    convertSecondsToHoursAndMinutes(activeCodingTime);

  const totalAiCodingTime = data.data.reduce((total, day) => {
    const aiCategory = day.categories.find(
      (category) => category.name.toLowerCase() === "ai coding"
    );
    return total + (aiCategory?.total_seconds || 0);
  }, 0);

  const aiCodingPercentage =
    data.cumulative_total.seconds > 0
      ? (totalAiCodingTime / data.cumulative_total.seconds) * 100
      : 0;

  const formattedAiCodingTime =
    convertSecondsToHoursAndMinutes(totalAiCodingTime);

  // Count days with non-zero activity for more accurate averages
  const nonZeroDays = data.data.filter(
    (day) => day.grand_total.total_seconds > 0
  ).length;
  const nonZeroAiDays = data.data.filter((day) => {
    const aiCategory = day.categories.find(
      (category) => category.name.toLowerCase() === "ai coding"
    );
    return (aiCategory?.total_seconds || 0) > 0;
  }).length;
  const formattedAverageAiTime = convertSecondsToHoursAndMinutes(
    nonZeroAiDays > 0 ? totalAiCodingTime / nonZeroAiDays : 0
  );

  const metrics: DashboardStatsMetric[] = [
    {
      label: "Code Time",
      value: convertSecondsToHoursAndMinutes(data.cumulative_total.seconds),
      detail: "In your editor",
      average: convertSecondsToHoursAndMinutes(
        nonZeroDays > 0 ? data.cumulative_total.seconds / nonZeroDays : 0
      ),
    },
    {
      label: "Active Code Time",
      value: formattedActiveCodingTime,
      detail: "Writing code",
      average: convertSecondsToHoursAndMinutes(
        nonZeroDays > 0 ? activeCodingTime / nonZeroDays : 0
      ),
    },
    {
      label: "AI Usage",
      value: formattedAiCodingTime,
      detail: `${aiCodingPercentage.toFixed(1)}% of total`,
      average: formattedAverageAiTime,
    },
  ];

  if (data.line_additions) {
    const { ai_additions, human_additions, ai_percentage } =
      data.line_additions;
    metrics.push({
      label: "Lines written by AI",
      value: ai_percentage === null ? "—" : `${ai_percentage.toFixed(1)}%`,
      detail:
        ai_percentage === null
          ? "No recorded additions"
          : `${ai_additions.toLocaleString()} AI lines added`,
      footer:
        ai_percentage === null
          ? undefined
          : `${human_additions.toLocaleString()} human lines added`,
    });
  }

  return (
    <DashboardStatsCards
      metrics={metrics}
      searchParams={searchParams}
      baseUrl={baseUrl}
      timeZone={timeZone}
      dayBaseUrl={dayBaseUrl}
    />
  );
}

export function DashboardStatsCards({
  metrics,
  searchParams,
  baseUrl,
  showToday,
  timeZone,
  reportingToday,
  dayBaseUrl,
}: {
  metrics: DashboardStatsMetric[];
  searchParams: Record<string, any>;
  baseUrl?: string;
  showToday?: boolean;
  timeZone?: string;
  reportingToday?: string;
  dayBaseUrl?: string;
}) {
  return (
    <section aria-label="Coding summary" className="space-y-3">
      <DashboardPeriodSelectorV2
        searchParams={searchParams}
        baseUrl={baseUrl}
        showToday={showToday}
        timeZone={timeZone}
        reportingToday={reportingToday}
        dayBaseUrl={dayBaseUrl}
      />
      <div
        className={cn(
          "grid grid-cols-2 divide-border overflow-hidden rounded-xl border bg-card text-card-foreground sm:divide-x",
          metrics.length === 4 ? "sm:grid-cols-4" : "sm:grid-cols-3"
        )}
      >
        {metrics.map(({ label, value, detail, average, footer }, index) => (
          <article
            key={label}
            className={cn(
              "min-w-0 px-3 py-3 sm:p-4",
              metrics.length === 4
                ? cn(
                    index < 2 && "border-b sm:border-b-0",
                    index % 2 === 1 && "border-l sm:border-l-0"
                  )
                : cn(
                    index === 0 &&
                      "col-span-2 border-b sm:col-span-1 sm:border-b-0",
                    index === 2 && "border-l sm:border-l-0"
                  )
            )}
          >
            <h2 className="text-xs font-medium leading-tight text-muted-foreground sm:text-sm">
              {label}
            </h2>
            <p
              className={cn(
                "mt-1 text-xl font-semibold tracking-tight tabular-nums sm:text-3xl",
                index === 0 && "text-3xl",
                index === 2 &&
                  "text-violet-700 [:where(.dark)_&]:text-violet-300"
              )}
            >
              {value}
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">{detail}</p>
            {(footer ?? average) !== undefined && (
              <p className="mt-2 text-xs tabular-nums text-muted-foreground">
                {footer ?? `${average?.trim()} / day avg.`}
              </p>
            )}
          </article>
        ))}
      </div>
    </section>
  );
}

export function StatsSection() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
      <Card className="border-gray-800 overflow-hidden">
        <CardContent className="p-0">
          <div className="p-4">
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-gray-400 text-sm font-medium">Projects</h3>
              <Code className="h-4 w-4 text-blue-400" />
            </div>
            <p className="text-2xl font-bold">12</p>
          </div>
          <div className="h-1 w-full bg-gradient-to-r from-blue-500 to-blue-600"></div>
        </CardContent>
      </Card>

      <Card className="border-gray-800 overflow-hidden">
        <CardContent className="p-0">
          <div className="p-4">
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-gray-400 text-sm font-medium">Languages</h3>
              <Code className="h-4 w-4 text-purple-400" />
            </div>
            <p className="text-2xl font-bold">8</p>
          </div>
          <div className="h-1 w-full bg-gradient-to-r from-purple-500 to-purple-600"></div>
        </CardContent>
      </Card>

      <Card className="border-gray-800 overflow-hidden">
        <CardContent className="p-0">
          <div className="p-4">
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-gray-400 text-sm font-medium">Commits</h3>
              <GitBranch className="h-4 w-4 text-teal-400" />
            </div>
            <p className="text-2xl font-bold">47</p>
          </div>
          <div className="h-1 w-full bg-gradient-to-r from-teal-500 to-teal-600"></div>
        </CardContent>
      </Card>

      <Card className="border-gray-800 overflow-hidden">
        <CardContent className="p-0">
          <div className="p-4">
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-gray-400 text-sm font-medium">Avg. Daily</h3>
              <Clock className="h-4 w-4 text-amber-400" />
            </div>
            <p className="text-2xl font-bold">5.4h</p>
          </div>
          <div className="h-1 w-full bg-gradient-to-r from-amber-500 to-amber-600"></div>
        </CardContent>
      </Card>
    </div>
  );
}
