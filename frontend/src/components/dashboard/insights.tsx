import type { ReactNode } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { ActivityTimeline } from "~/components/charts/activity-timeline";
import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card";
import { COLORS } from "~/lib/constants";
import { formatDayDuration, formatDayLabel } from "~/lib/dashboard/day";
import type {
  InsightsActivity,
  LineChanges,
} from "~/lib/dashboard/insights.functions";

const weekdays = [
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
  "Sunday",
];

const lineSeries = [
  { key: "ai_additions", name: "AI additions", color: "#7c3aed" },
  { key: "ai_deletions", name: "AI deletions", color: "#a855f7" },
  { key: "human_additions", name: "Human additions", color: "#b45309" },
  { key: "human_deletions", name: "Human deletions", color: "#e57231" },
] satisfies { key: keyof LineChanges; name: string; color: string }[];

const formatLines = (value: number) => `${value.toLocaleString("en-US")} lines`;
const formatPercent = (value: number) => `${Number(value.toFixed(1))}%`;
const emptyTimeline = "No activity in this period.";
const emptyLines = "No line changes recorded in this period.";
const tooltipStyle = {
  background: "var(--popover)",
  color: "var(--popover-foreground)",
  border: "1px solid var(--border)",
  borderRadius: "0.5rem",
};

function InsightsCard({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children: ReactNode;
}) {
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle>
          <h2>{title}</h2>
        </CardTitle>
        {description && (
          <p className="text-sm text-muted-foreground">{description}</p>
        )}
      </CardHeader>
      <CardContent className="min-w-0">{children}</CardContent>
    </Card>
  );
}

function WeekdayAverage({ activity }: { activity: InsightsActivity }) {
  const categories = activity.breakdowns.categories ?? [];
  const totals = weekdays.map((weekday) => ({
    weekday,
    count: 0,
    seconds: new Map<string, number>(),
  }));

  for (const { date } of activity.days) {
    const index = (new Date(`${date}T00:00:00Z`).getUTCDay() + 6) % 7;
    const day = totals[index];
    day.count++;
    for (const [category, seconds] of Object.entries(
      activity.daily_categories[date] ?? {},
    )) {
      day.seconds.set(category, (day.seconds.get(category) ?? 0) + seconds);
    }
  }

  return (
    <InsightsCard title="Weekday Average">
      {categories.length === 0 ? (
        <p className="text-sm text-muted-foreground">{emptyTimeline}</p>
      ) : (
        <div className="h-64 min-w-0">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={totals} margin={{ left: 0, right: 8, top: 8 }}>
              <CartesianGrid vertical={false} stroke="var(--border)" />
              <XAxis
                dataKey="weekday"
                tickFormatter={(day: string) => day.slice(0, 3)}
                tickLine={false}
                tick={{ fill: "var(--muted-foreground)", fontSize: 12 }}
              />
              <YAxis
                width={48}
                tickLine={false}
                axisLine={false}
                tick={{ fill: "var(--muted-foreground)", fontSize: 11 }}
                tickFormatter={(seconds: number) =>
                  seconds >= 3600
                    ? `${Number((seconds / 3600).toFixed(1))}h`
                    : `${Math.round(seconds / 60)}m`
                }
              />
              <Tooltip
                contentStyle={tooltipStyle}
                itemStyle={{ color: "var(--popover-foreground)" }}
                cursor={{ fill: "var(--muted)", opacity: 0.5 }}
                formatter={(value) => formatDayDuration(Number(value))}
              />
              {categories.map(({ name }) => (
                <Bar
                  key={name}
                  name={
                    name === "ai coding"
                      ? "AI coding"
                      : name.charAt(0).toUpperCase() + name.slice(1)
                  }
                  dataKey={(day: (typeof totals)[number]) =>
                    (day.seconds.get(name) ?? 0) / Math.max(1, day.count)
                  }
                  stackId="activity"
                  fill={
                    COLORS.categories[name] ??
                    COLORS.categories[name.replaceAll(" ", "_")] ??
                    COLORS.categories.unknown
                  }
                  isAnimationActive={false}
                />
              ))}
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}
    </InsightsCard>
  );
}

type PieSlice = { name: string; value: number; color: string };

function LineChangesPie({
  title,
  slices,
}: {
  title: string;
  slices: PieSlice[];
}) {
  const total = slices.reduce((sum, slice) => sum + slice.value, 0);
  return (
    <figure className="min-w-0 text-center">
      <figcaption className="font-medium">{title}</figcaption>
      <div className="mx-auto h-48 max-w-72">
        <ResponsiveContainer width="100%" height="100%">
          <PieChart>
            <Pie
              data={slices.filter(({ value }) => value > 0)}
              dataKey="value"
              nameKey="name"
              outerRadius="84%"
              isAnimationActive={false}
              stroke="var(--card)"
              labelLine={false}
              label={({ percent, cx, cy, midAngle, outerRadius }) => {
                if (percent == null || percent < 0.08) return null;
                const angle = (-Number(midAngle) * Math.PI) / 180;
                const radius = Number(outerRadius) * 0.65;
                return (
                  <text
                    x={Number(cx) + radius * Math.cos(angle)}
                    y={Number(cy) + radius * Math.sin(angle)}
                    textAnchor="middle"
                    dominantBaseline="central"
                    fill="white"
                    fontSize={12}
                    fontWeight={600}
                  >
                    {formatPercent(percent * 100)}
                  </text>
                );
              }}
            >
              {slices
                .filter(({ value }) => value > 0)
                .map(({ name, color }) => (
                  <Cell key={name} fill={color} />
                ))}
            </Pie>
            <Tooltip
              contentStyle={tooltipStyle}
              itemStyle={{ color: "var(--popover-foreground)" }}
              formatter={(value) => formatLines(Number(value))}
            />
          </PieChart>
        </ResponsiveContainer>
      </div>
      <ul className="flex flex-wrap justify-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
        {slices.map(({ name, value, color }) => (
          <li
            key={name}
            className="flex items-center gap-1.5"
            title={formatLines(value)}
          >
            <span
              aria-hidden="true"
              className="size-2.5 rounded-sm"
              style={{ backgroundColor: color }}
            />
            {name} ({formatPercent((100 * value) / total)})
          </li>
        ))}
      </ul>
    </figure>
  );
}

export function Insights({ activity }: { activity: InsightsActivity }) {
  const { days, breakdowns, ai_coding_percentage: aiPercentage } = activity;
  const first = days.at(0);
  const last = days.at(-1);
  const totalSeconds = days.reduce((sum, { seconds }) => sum + seconds, 0);
  const peak = days.reduce<(typeof days)[number] | undefined>(
    (best, day) => (day.seconds > (best?.seconds ?? 0) ? day : best),
    undefined,
  );

  const daily = days.map(({ date, seconds }) => {
    const categories = activity.daily_categories[date];
    const manual = categories?.coding ?? 0;
    const ai = categories?.["ai coding"] ?? 0;
    const lines = activity.daily_line_changes[date];
    return {
      date,
      seconds,
      manual,
      ai,
      aiPercent: manual + ai > 0 ? (100 * ai) / (manual + ai) : 0,
      manualLines:
        (lines?.human_additions ?? 0) + (lines?.human_deletions ?? 0),
      aiLines: (lines?.ai_additions ?? 0) + (lines?.ai_deletions ?? 0),
    };
  });

  const lineDays = Object.values(activity.daily_line_changes);
  const splits = lineSeries.map(({ key, name, color }) => ({
    name,
    color,
    value: lineDays.reduce((sum, day) => sum + day[key], 0),
  }));
  const authorship = [
    {
      name: "AI",
      color: splits[0].color,
      value: splits[0].value + splits[1].value,
    },
    {
      name: "Human",
      color: splits[2].color,
      value: splits[2].value + splits[3].value,
    },
  ];

  const timelines = [
    { title: "Activity", key: "seconds", emptyMessage: emptyTimeline },
    {
      title: "AI Percentage",
      key: "aiPercent",
      emptyMessage: "No AI coding time in this period.",
      colorClass: "bg-violet-600",
      maximum: 100,
      formatValue: formatPercent,
    },
    {
      title: "Manual Coding Hours",
      key: "manual",
      emptyMessage: "No manual coding time in this period.",
      colorClass: "bg-amber-600",
    },
    {
      title: "Manual Coding Lines",
      key: "manualLines",
      emptyMessage: "No human line changes recorded in this period.",
      colorClass: "bg-amber-600",
      formatValue: formatLines,
    },
    {
      title: "AI Coding Hours",
      key: "ai",
      emptyMessage: "No AI coding time in this period.",
      colorClass: "bg-violet-600",
    },
    {
      title: "AI Coding Lines",
      key: "aiLines",
      emptyMessage: "No AI line changes recorded in this period.",
      colorClass: "bg-violet-600",
      formatValue: formatLines,
    },
  ] as const;

  const rankings = [
    { title: "Top Projects", items: breakdowns.projects },
    { title: "Top Languages", items: breakdowns.languages },
    { title: "Top OS", items: breakdowns.operating_systems },
  ];

  return (
    <div className="my-6 min-w-0 space-y-6">
      <header className="space-y-1">
        <h1 className="text-4xl font-semibold">Insights</h1>
        {first && last && (
          <p className="text-sm text-muted-foreground">
            {formatDayLabel(first.date)} – {formatDayLabel(last.date)}
          </p>
        )}
      </header>
      <WeekdayAverage activity={activity} />
      {timelines.map(({ title, key, ...options }) => (
        <InsightsCard
          key={title}
          title={title}
          description={
            key === "aiPercent" && aiPercentage != null
              ? `${formatPercent(aiPercentage)} of coding time`
              : undefined
          }
        >
          <ActivityTimeline
            {...options}
            days={daily.map((day) => ({ date: day.date, value: day[key] }))}
            label={title}
          />
        </InsightsCard>
      ))}
      <InsightsCard title="AI vs Human">
        {lineDays.length > 0 ? (
          <div className="grid gap-6 md:grid-cols-2">
            <LineChangesPie title="Total changed lines" slices={authorship} />
            <LineChangesPie title="Additions and deletions" slices={splits} />
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{emptyLines}</p>
        )}
      </InsightsCard>
      <div className="grid gap-4 sm:grid-cols-2">
        <InsightsCard title="Past Year">
          {formatDayDuration(totalSeconds)} of activity
        </InsightsCard>
        <InsightsCard title="Daily Average">
          {formatDayDuration(days.length ? totalSeconds / days.length : 0)} per
          day
        </InsightsCard>
        {rankings.map(({ title, items }) => {
          const top = items
            ?.filter(({ name }) => name.toLowerCase() !== "unknown")
            .slice(0, 3);
          return (
            <InsightsCard key={title} title={title}>
              {top?.length ? (
                <ol className="space-y-2">
                  {top.map(({ name, seconds }) => (
                    <li key={name} className="flex justify-between gap-3">
                      <span className="min-w-0 break-words">{name}</span>
                      <span className="shrink-0 text-muted-foreground tabular-nums">
                        {formatDayDuration(seconds)}
                      </span>
                    </li>
                  ))}
                </ol>
              ) : (
                <p className="text-sm text-muted-foreground">{emptyTimeline}</p>
              )}
            </InsightsCard>
          );
        })}
        <InsightsCard title="Most Active Day">
          {peak ? (
            <p>
              {formatDayLabel(peak.date)}{" "}
              <span className="text-muted-foreground">
                · {formatDayDuration(peak.seconds)}
              </span>
            </p>
          ) : (
            <p className="text-sm text-muted-foreground">{emptyTimeline}</p>
          )}
        </InsightsCard>
      </div>
    </div>
  );
}
