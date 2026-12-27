import { BarChart3, Boxes } from "lucide-react";
import { useState } from "react";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import {
  DashboardStatsCards,
  type DashboardStatsMetric,
} from "~/components/custom/dashboard-stats-summary";
import { Button } from "~/components/ui/button";
import { transparentize } from "~/lib/utils";

import { StackedTooltipContent } from "../charts/StackedTooltipContent";

const hour = (value: number) => value * 3600;

const sampleProjects = [
  { dataKey: "orbital", name: "Orbital Flow", color: "#3182bd" },
  { dataKey: "nova", name: "Nova Ledger", color: "#8b5cf6" },
  { dataKey: "relay", name: "Relay Station", color: "#14b8a6" },
  { dataKey: "frontier", name: "Freelance Frontier", color: "#f59e0b" },
] as const;

type ContributorKey = "jemilu" | "johnny" | "jane";
type Contributor = {
  name: string;
  slug: string;
  hours: number;
  average: number;
  color: string;
  dataKey: ContributorKey;
};

const contributors: Contributor[] = [
  {
    name: "Jemilu Mohammed",
    slug: "jemilu-mohammed",
    hours: 9 * 3600 + 32 * 60,
    average: 2 * 3600 + 23 * 60,
    color: "#3182bd",
    dataKey: "jemilu",
  },
  {
    name: "Johnny Doe",
    slug: "johnny-doe",
    hours: 5 * 3600 + 4 * 60,
    average: 1 * 3600 + 41 * 60,
    color: "#2ca02c",
    dataKey: "johnny",
  },
  {
    name: "Jane Gemini",
    slug: "jane-gemini",
    hours: 0,
    average: 0,
    color: "#ed7d31",
    dataKey: "jane",
  },
];

const dailyActivity = [
  { date: "Apr 8th", jemilu: hour(0.8), johnny: hour(0.3), jane: 0 },
  { date: "Apr 9th", jemilu: hour(3.7), johnny: hour(1.8), jane: 0 },
  { date: "Apr 10th", jemilu: hour(3.2), johnny: hour(1.9), jane: 0 },
  { date: "Apr 11th", jemilu: 0, johnny: hour(0.9), jane: 0 },
  { date: "Apr 12th", jemilu: hour(1.83), johnny: hour(0.17), jane: 0 },
  { date: "Apr 13th", jemilu: 0, johnny: 0, jane: 0 },
  { date: "Apr 14th", jemilu: 0, johnny: 0, jane: 0 },
];

const days = dailyActivity.reduce<
  Array<{ date: string; jemilu: number; johnny: number; jane: number }>
>((totals, day) => {
  const previous = totals.at(-1);
  totals.push({
    date: day.date,
    jemilu: (previous?.jemilu ?? 0) + day.jemilu,
    johnny: (previous?.johnny ?? 0) + day.johnny,
    jane: (previous?.jane ?? 0) + day.jane,
  });
  return totals;
}, []);

const dailyActivityWithTotal = dailyActivity.map((day) => ({
  ...day,
  total: day.jemilu + day.johnny + day.jane,
}));

const projectActivity = dailyActivityWithTotal.map(({ date, total }, index) => {
  const orbital = Math.round(total * (index % 2 === 0 ? 0.45 : 0.2));
  const nova = Math.round(total * (index % 2 === 0 ? 0.15 : 0.4));
  const relay = Math.round(total * 0.25);
  const frontier = total - orbital - nova - relay;
  return { date, orbital, nova, relay, frontier, total };
});

const totalSeconds = contributors.reduce(
  (total, member) => total + member.hours,
  0
);

function formatDuration(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const remainingMinutes = minutes % 60;
  if (hours === 0) return `${remainingMinutes} mins`;
  if (remainingMinutes === 0) return `${hours} hrs`;
  return `${hours} hrs ${remainingMinutes} mins`;
}

function ActivityChart({
  dailyBars,
  chartData,
  series,
}: {
  dailyBars: boolean;
  chartData: { date: string }[];
  series: readonly { dataKey: string; name: string; color: string }[];
}) {
  return (
    <div className="h-80 min-w-0 w-full px-2 pb-3 sm:px-4">
      <ResponsiveContainer width="100%" height="100%">
        <ComposedChart
          data={chartData}
          margin={{ top: 10, right: 12, left: 0, bottom: 0 }}
        >
          <CartesianGrid stroke="#d4d4d4" vertical={false} />
          <XAxis
            dataKey="date"
            tick={{ fontSize: 12 }}
            tickLine={false}
            axisLine={false}
            minTickGap={12}
          />
          <YAxis
            tickFormatter={(seconds: number) =>
              Number((seconds / 3600).toFixed(1)).toString()
            }
            tick={{ fontSize: 12 }}
            tickLine={false}
            axisLine={false}
            width={34}
          />
          <Tooltip
            wrapperStyle={{ zIndex: 500 }}
            content={StackedTooltipContent as any}
            cursor={false}
          />
          {dailyBars ? (
            <>
              {series.map((member) => (
                <Bar
                  key={member.dataKey}
                  dataKey={member.dataKey}
                  name={member.name}
                  fill={transparentize(member.color, 0.83)}
                  stroke={member.color}
                  stackId="activity"
                  strokeWidth={1.8}
                />
              ))}
              <Line
                type="monotone"
                dataKey="total"
                name="Total"
                stroke="#ffffff"
                dot={false}
                strokeWidth={1.5}
                tooltipType="none"
              />
            </>
          ) : (
            series.map((member) => (
              <Line
                key={member.dataKey}
                type="monotone"
                dataKey={member.dataKey}
                name={member.name}
                stroke={member.color}
                strokeWidth={2}
                dot={{ r: 3 }}
                activeDot={{ r: 5 }}
              />
            ))
          )}
        </ComposedChart>
      </ResponsiveContainer>
    </div>
  );
}

function MemberContributionsByProject() {
  const [projectKey, setProjectKey] = useState<string>(
    sampleProjects[0].dataKey
  );
  const project =
    sampleProjects.find(({ dataKey }) => dataKey === projectKey) ??
    sampleProjects[0];

  const activity = dailyActivity.map((day, index) => {
    const projectDay = projectActivity[index];
    const total = projectDay[project.dataKey];
    // Allocate sample project time in proportion to each member's daily activity.
    const share = projectDay.total ? total / projectDay.total : 0;
    return {
      date: day.date,
      jemilu: day.jemilu * share,
      johnny: day.johnny * share,
      jane: day.jane * share,
      total,
    };
  });

  return (
    <section className="overflow-hidden rounded-xl border bg-card text-card-foreground shadow-sm">
      <header className="flex flex-wrap items-center justify-between gap-3 border-b bg-muted/40 px-4 py-3 sm:px-5">
        <h2 className="text-lg font-medium">Member contributions by project</h2>
        <select
          aria-label="Project"
          className="h-8 rounded-lg border bg-background px-2 text-sm focus-visible:outline-2 focus-visible:outline-ring"
          value={project.dataKey}
          onChange={(event) => setProjectKey(event.target.value)}
        >
          {sampleProjects.map(({ dataKey, name }) => (
            <option key={dataKey} value={dataKey}>
              {name}
            </option>
          ))}
        </select>
      </header>
      <div className="min-w-0 p-3 sm:p-5">
        <ActivityChart dailyBars chartData={activity} series={contributors} />
      </div>
      <div className="overflow-x-auto px-4 pb-4 sm:px-5 sm:pb-5">
        <table className="w-full min-w-[520px] text-left text-sm">
          <thead className="border-b text-muted-foreground">
            <tr>
              <th className="px-2 py-3 font-normal">Member</th>
              <th className="px-2 py-3 font-normal">Hours Coded</th>
              <th className="px-2 py-3 font-normal">Daily Average</th>
            </tr>
          </thead>
          <tbody className="divide-y">
            {contributors.map((member) => {
              const seconds = activity.reduce(
                (sum, day) => sum + day[member.dataKey],
                0
              );
              return (
                <tr key={member.dataKey}>
                  <td
                    className="px-2 py-3 font-medium"
                    style={{ color: member.color }}
                  >
                    {member.name}
                  </td>
                  <td className="px-2 py-3">{formatDuration(seconds)}</td>
                  <td className="px-2 py-3">
                    {formatDuration(seconds / activity.length)}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}

export function OrganizationDashboard({
  organization,
  searchParams,
}: {
  organization: { id: string; slug: string; name: string; role: string };
  searchParams: Record<string, any>;
}) {
  const [dailyBars, setDailyBars] = useState(true);
  const activeDays = dailyActivity.filter(
    (day) => day.jemilu + day.johnny + day.jane > 0
  ).length;
  const metrics: DashboardStatsMetric[] = [
    {
      label: "Code Time",
      value: formatDuration(totalSeconds),
      detail: `Across ${contributors.length} members`,
      average: formatDuration(totalSeconds / Math.max(activeDays, 1)),
    },
    {
      label: "Active Code Time",
      value: "—",
      detail: "Not included in sample data",
      average: "—",
    },
    {
      label: "AI Usage",
      value: "—",
      detail: "Not included in sample data",
      average: "—",
    },
  ];

  return (
    <div className="main-dashboard min-w-0 space-y-4 px-3 py-4 sm:px-5 md:px-0 md:py-6">
      <section className="overflow-hidden rounded-xl border bg-card text-card-foreground shadow-sm">
        <header className="flex items-center gap-2 border-b bg-muted/40 px-4 py-3 sm:px-5">
          <BarChart3 className="size-5 text-muted-foreground" />
          <h1 className="text-lg font-medium">Your team dashboard</h1>
          <span className="ml-auto rounded-full border bg-background px-2 py-0.5 text-xs text-muted-foreground">
            Sample data
          </span>
        </header>
        <div className="px-4 py-4 sm:px-5">
          <p className="text-sm text-muted-foreground">{organization.name}</p>
        </div>
      </section>

      <DashboardStatsCards
        metrics={metrics}
        searchParams={searchParams}
        baseUrl="/dashboard"
        showToday={false}
      />

      <section className="overflow-hidden rounded-xl border bg-card text-card-foreground shadow-sm">
        <header className="flex items-center justify-between gap-3 border-b bg-muted/40 px-4 py-2 sm:px-5">
          <h2 className="text-lg font-medium">Contributors</h2>
          <Button
            type="button"
            size="sm"
            variant="outline"
            aria-label={
              dailyBars
                ? "Show cumulative contributor lines"
                : "Show daily activity bars"
            }
            onClick={() => setDailyBars((current) => !current)}
          >
            {dailyBars ? "Cumulative lines" : "Daily activity"}
          </Button>
        </header>
        <div className="min-w-0 p-3 sm:p-5">
          <ActivityChart
            dailyBars={dailyBars}
            chartData={dailyBars ? dailyActivityWithTotal : days}
            series={contributors}
          />
        </div>
        <div className="overflow-x-auto px-4 pb-4 sm:px-5 sm:pb-5">
          <table className="w-full min-w-[520px] text-left text-sm">
            <thead className="border-b text-muted-foreground">
              <tr>
                <th className="px-2 py-3 font-normal">Member</th>
                <th className="px-2 py-3 font-normal">Hours Coded</th>
                <th className="px-2 py-3 font-normal">Daily Average</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {contributors.map((member) => (
                <tr key={member.name}>
                  <td
                    className="px-2 py-3 font-medium"
                    style={{ color: member.color }}
                  >
                    {organization.role === "owner" ||
                    organization.role === "admin" ? (
                      <a
                        className="hover:underline"
                        href={`/dashboard/organization/${organization.id}/${member.slug}`}
                      >
                        {member.name}
                      </a>
                    ) : (
                      member.name
                    )}
                  </td>
                  <td className="px-2 py-3">{formatDuration(member.hours)}</td>
                  <td className="px-2 py-3">
                    {formatDuration(member.average)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="overflow-hidden rounded-xl border bg-card text-card-foreground shadow-sm">
        <header className="flex items-center gap-2 border-b bg-muted/40 px-4 py-3 sm:px-5">
          <Boxes className="size-5 text-muted-foreground" aria-hidden="true" />
          <h2 className="text-lg font-medium">Organization projects</h2>
        </header>
        <div className="min-w-0 p-3 sm:p-5">
          <ActivityChart
            dailyBars
            chartData={projectActivity}
            series={sampleProjects}
          />
        </div>
        <div className="overflow-x-auto px-4 pb-4 sm:px-5 sm:pb-5">
          <table className="w-full min-w-[520px] text-left text-sm">
            <thead className="border-b text-muted-foreground">
              <tr>
                <th className="px-2 py-3 font-normal">Project</th>
                <th className="px-2 py-3 font-normal">Hours Coded</th>
                <th className="px-2 py-3 font-normal">Daily Average</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {sampleProjects.map((project) => {
                const seconds = projectActivity.reduce(
                  (sum, day) => sum + day[project.dataKey],
                  0
                );
                return (
                  <tr key={project.dataKey}>
                    <td
                      className="px-2 py-3 font-medium"
                      style={{ color: project.color }}
                    >
                      {project.name}
                    </td>
                    <td className="px-2 py-3">{formatDuration(seconds)}</td>
                    <td className="px-2 py-3">
                      {formatDuration(seconds / projectActivity.length)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>

      <MemberContributionsByProject />
    </div>
  );
}

export function isOrganizationSampleMember(memberSlug: string) {
  return contributors.some((member) => member.slug === memberSlug);
}
