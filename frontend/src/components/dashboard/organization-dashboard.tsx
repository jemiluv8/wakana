import { ChevronDown } from "lucide-react";
import { type ReactNode, useState } from "react";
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
  compact = false,
}: {
  compact?: boolean;
  dailyBars: boolean;
  chartData: { date: string }[];
  series: readonly { dataKey: string; name: string; color: string }[];
}) {
  return (
    <div
      className={`min-w-0 w-full px-2 pb-3 sm:px-4 ${compact ? "h-48" : "h-80"}`}
    >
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

function DashboardSection({
  title,
  actions,
  children,
}: {
  title: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(true);
  return (
    <section className="overflow-hidden rounded-xl border bg-card text-card-foreground shadow-sm">
      <header className="flex flex-wrap items-center gap-3 bg-muted/40 px-4 py-3 sm:px-5">
        <h2 className="mr-auto text-lg font-medium">{title}</h2>
        {open && actions}
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-expanded={open}
          aria-label={open ? `Collapse ${title}` : `Expand ${title}`}
          onClick={() => setOpen((current) => !current)}
        >
          <ChevronDown
            className={open ? "" : "-rotate-90"}
            aria-hidden="true"
          />
        </Button>
      </header>
      {open && <div className="border-t">{children}</div>}
    </section>
  );
}

const categories = [
  { dataKey: "ai", name: "AI Coding", color: "#818cf8", share: 0.45 },
  { dataKey: "coding", name: "Coding", color: "#38bdf8", share: 0.35 },
  { dataKey: "debugging", name: "Debugging", color: "#f59e0b", share: 0.12 },
  { dataKey: "review", name: "Code Review", color: "#f472b6", share: 0.08 },
] as const;

const categoryActivity = categories.map((category) => ({
  ...category,
  days: dailyActivity.map(({ date, jemilu, johnny, jane }, index) => {
    // Shift time between AI Coding and Coding so the sample mix varies by day.
    const shift = index % 2 === 0 ? 0.1 : -0.1;
    const share =
      category.share +
      (category.dataKey === "ai"
        ? shift
        : category.dataKey === "coding"
          ? -shift
          : 0);
    return {
      date,
      jemilu: jemilu * share,
      johnny: johnny * share,
      jane: jane * share,
      total: (jemilu + johnny + jane) * share,
    };
  }),
}));

const categoryOverview = dailyActivityWithTotal.map(
  ({ date, total }, index) => ({
    date,
    total,
    ...Object.fromEntries(
      categoryActivity.map(({ dataKey, days }) => [dataKey, days[index].total])
    ),
  })
);

function ActivityBreakdownCard({
  title,
  overview,
  breakdowns,
}: {
  title: string;
  overview: { date: string }[];
  breakdowns: {
    dataKey: string;
    name: string;
    color: string;
    days: ({ date: string; total: number } & Record<ContributorKey, number>)[];
  }[];
}) {
  return (
    <DashboardSection title={title}>
      <div className="min-w-0 p-3 sm:p-5">
        <ActivityChart dailyBars chartData={overview} series={breakdowns} />
      </div>
      <div className="divide-y border-t">
        {breakdowns.map((entry) => (
          <details key={entry.dataKey} className="group">
            <summary className="flex cursor-pointer list-none items-center gap-3 px-4 py-3 hover:bg-muted/40 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring sm:px-5 [&::-webkit-details-marker]:hidden">
              <span
                className="size-2.5 rounded-full"
                style={{ backgroundColor: entry.color }}
                aria-hidden="true"
              />
              <span className="mr-auto text-sm font-medium">{entry.name}</span>
              <span className="text-sm tabular-nums text-muted-foreground">
                {formatDuration(
                  entry.days.reduce((sum, day) => sum + day.total, 0)
                )}
              </span>
              <ChevronDown
                className="size-4 -rotate-90 text-muted-foreground group-open:rotate-0"
                aria-hidden="true"
              />
            </summary>
            <div className="grid min-w-0 gap-4 px-4 pb-4 sm:px-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
              <ul aria-label="Contributor hours" className="divide-y text-sm">
                {contributors.map((member) => (
                  <li
                    key={member.dataKey}
                    className="flex justify-between gap-3 py-2"
                  >
                    <span style={{ color: member.color }}>{member.name}</span>
                    <span className="shrink-0 tabular-nums">
                      {formatDuration(
                        entry.days.reduce(
                          (sum, day) => sum + day[member.dataKey],
                          0
                        )
                      )}
                    </span>
                  </li>
                ))}
              </ul>
              <ActivityChart
                dailyBars
                chartData={entry.days}
                series={contributors}
                compact
              />
            </div>
          </details>
        ))}
      </div>
    </DashboardSection>
  );
}

function projectContributorDays(
  projectKey: (typeof sampleProjects)[number]["dataKey"]
) {
  return dailyActivity.map((day, index) => {
    const projectDay = projectActivity[index];
    const total = projectDay[projectKey];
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
}

const projectBreakdowns = sampleProjects.map((project) => ({
  ...project,
  days: projectContributorDays(project.dataKey),
}));

function MemberContributionsByProject() {
  const [projectKey, setProjectKey] = useState<string>(
    sampleProjects[0].dataKey
  );
  const project =
    sampleProjects.find(({ dataKey }) => dataKey === projectKey) ??
    sampleProjects[0];

  const activity = projectContributorDays(project.dataKey);

  return (
    <DashboardSection
      title="Member contributions by project"
      actions={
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
      }
    >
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
    </DashboardSection>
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
    {
      label: "Lines written by AI",
      value: "35%",
      detail:
        "350 AI · 650 human · 200 unattributed lines. 83% attribution coverage.",
    },
  ];

  return (
    <div className="main-dashboard min-w-0 space-y-4 px-3 py-4 sm:px-5 md:px-0 md:py-6">
      <DashboardSection
        title="Your team dashboard"
        actions={
          <span className="rounded-full border bg-background px-2 py-0.5 text-xs text-muted-foreground">
            Sample data
          </span>
        }
      >
        <p className="px-4 py-4 text-sm text-muted-foreground sm:px-5">
          {organization.name}
        </p>
      </DashboardSection>

      <DashboardStatsCards
        metrics={metrics}
        searchParams={searchParams}
        baseUrl="/dashboard"
        showToday={false}
      />

      <DashboardSection
        title="Contributors"
        actions={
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
        }
      >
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
      </DashboardSection>

      <ActivityBreakdownCard
        title="Organization projects"
        overview={projectActivity}
        breakdowns={projectBreakdowns}
      />

      <MemberContributionsByProject />
      <ActivityBreakdownCard
        title="Categories"
        overview={categoryOverview}
        breakdowns={categoryActivity}
      />
    </div>
  );
}

export function isOrganizationSampleMember(memberSlug: string) {
  return contributors.some((member) => member.slug === memberSlug);
}
