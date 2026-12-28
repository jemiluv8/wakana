import { Link } from "@tanstack/react-router";
import { eachDayOfInterval, format, parseISO } from "date-fns";
import startCase from "lodash/startCase";
import { ChevronDown } from "lucide-react";
import { type ReactNode, useMemo, useState } from "react";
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
import { categoryColor } from "~/lib/constants";
import type { OrganizationSummary } from "~/lib/organizations.functions";
import { transparentize } from "~/lib/utils";

import { DailyLineChangesChart } from "../charts/DailyLineChangesChart";
import { StackedTooltipContent } from "../charts/StackedTooltipContent";

type Series = { dataKey: string; name: string; color: string };
type ActivityDay = { date: string; total: number } & Record<
  string,
  number | string
>;
type Breakdown = Series & { days: ActivityDay[] };
type Range = { start: string; end: string };

const colors = [
  "#3182bd",
  "#8b5cf6",
  "#14b8a6",
  "#ed7d31",
  "#be5291",
  "#2ca02c",
];

function seriesEntry(name: string, index: number, prefix: string): Series {
  return {
    name,
    dataKey: `${prefix}${index}`,
    color: colors[index % colors.length],
  };
}

function buildActivity(summary: OrganizationSummary, range: Range) {
  const members = new Map(
    summary.contributors.map(({ id, name }, index) => [
      id,
      { ...seriesEntry(name, index, "member"), id },
    ])
  );
  const dates = eachDayOfInterval({
    start: parseISO(range.start),
    end: parseISO(range.end),
  });
  const dateIndices = new Map(
    dates.map((date, index) => [format(date, "yyyy-MM-dd"), index])
  );
  const makeDays = (): ActivityDay[] =>
    dates.map((date) => ({
      date: format(date, "MMM d"),
      total: 0,
    }));

  const daily = makeDays();
  const projectOverview = makeDays();
  const categoryOverview = makeDays();
  const projects = new Map<string, Breakdown>();
  const categories = new Map<string, Breakdown>();
  let aiSeconds = 0;
  let totalSeconds = 0;

  function add(day: ActivityDay, key: string, seconds: number) {
    day[key] = secondsFor(day, key) + seconds;
    day.total += seconds;
  }

  function addBreakdown(
    entries: Map<string, Breakdown>,
    overview: ActivityDay[],
    name: string,
    index: number,
    member: Series,
    seconds: number,
    color?: string
  ) {
    let entry = entries.get(name);
    if (!entry) {
      entry = { ...seriesEntry(name, entries.size, "group"), days: makeDays() };
      if (color) entry.color = color;
      entries.set(name, entry);
    }
    add(entry.days[index], member.dataKey, seconds);
    add(overview[index], entry.dataKey, seconds);
  }

  for (const row of summary.activity) {
    const index = dateIndices.get(row.date);
    const member = members.get(row.member_id);
    if (index === undefined || !member) continue;
    add(daily[index], member.dataKey, row.seconds);
    for (const [project, seconds] of Object.entries(row.projects)) {
      addBreakdown(projects, projectOverview, project, index, member, seconds);
    }
    for (const [category, seconds] of Object.entries(row.categories)) {
      addBreakdown(
        categories,
        categoryOverview,
        startCase(category),
        index,
        member,
        seconds,
        categoryColor(category)
      );
      if (category.toLowerCase() === "ai coding") aiSeconds += seconds;
    }
    totalSeconds += row.seconds;
  }

  const contributors = Array.from(members.values());
  const cumulative = daily.map((day) => ({ ...day }));
  for (const { dataKey } of contributors) {
    let running = 0;
    for (const [index, day] of daily.entries()) {
      running += secondsFor(day, dataKey);
      cumulative[index][dataKey] = running;
    }
  }

  return {
    contributors,
    daily,
    cumulative,
    projectOverview,
    categoryOverview,
    projects: Array.from(projects.values()),
    categories: Array.from(categories.values()),
    totalSeconds,
    aiSeconds,
  };
}

function secondsFor(day: ActivityDay, key: string) {
  const seconds = day[key];
  return typeof seconds === "number" ? seconds : 0;
}

function memberTotal(days: ActivityDay[], key: string) {
  return days.reduce((sum, day) => sum + secondsFor(day, key), 0);
}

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
  series: Series[];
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
                name="total"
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

function BreakdownRow({
  name,
  color,
  total,
  children,
}: {
  name: string;
  color: string;
  total: ReactNode;
  children: ReactNode;
}) {
  return (
    <details className="group">
      <summary className="flex cursor-pointer list-none items-center gap-3 px-4 py-3 hover:bg-muted/40 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring sm:px-5 [&::-webkit-details-marker]:hidden">
        <span
          className="size-2.5 rounded-full"
          style={{ backgroundColor: color }}
          aria-hidden="true"
        />
        <span className="mr-auto text-sm font-medium">{name}</span>
        <span className="text-sm tabular-nums text-muted-foreground">
          {total}
        </span>
        <ChevronDown
          className="size-4 -rotate-90 text-muted-foreground group-open:rotate-0"
          aria-hidden="true"
        />
      </summary>
      {children}
    </details>
  );
}

function LineChangesBreakdowns({
  contributors,
}: {
  contributors: OrganizationSummary["contributors"];
}) {
  const authors = [
    {
      name: "AI",
      color: "#86efac",
      additions: "ai_additions",
      deletions: "ai_deletions",
    },
    {
      name: "Human",
      color: "#16a34a",
      additions: "human_additions",
      deletions: "human_deletions",
    },
  ] as const;

  return (
    <div className="divide-y border-t">
      {authors.map(({ name, color, additions, deletions }) => {
        const rows = contributors.map((member) => ({
          id: member.id,
          name: member.name,
          added: member.line_changes?.[additions] ?? 0,
          deleted: member.line_changes?.[deletions] ?? 0,
        }));
        const added = rows.reduce((total, row) => total + row.added, 0);
        const deleted = rows.reduce((total, row) => total + row.deleted, 0);

        return (
          <BreakdownRow
            key={name}
            name={name}
            color={color}
            total={`+${added.toLocaleString()} added · −${deleted.toLocaleString()} deleted`}
          >
            <div className="overflow-x-auto px-4 pb-3 sm:px-5">
              <table
                aria-label={`${name} line changes by contributor`}
                className="w-full text-left text-sm"
              >
                <thead className="border-b text-muted-foreground">
                  <tr>
                    <th scope="col" className="py-2 font-normal">
                      Contributor
                    </th>
                    <th
                      scope="col"
                      className="px-2 py-2 text-right font-normal"
                    >
                      Added
                    </th>
                    <th scope="col" className="py-2 text-right font-normal">
                      Deleted
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y">
                  {rows.map((row) => (
                    <tr key={row.id}>
                      <th scope="row" className="break-words py-2 font-medium">
                        {row.name}
                      </th>
                      <td className="px-2 py-2 text-right tabular-nums">
                        {row.added.toLocaleString()}
                      </td>
                      <td className="py-2 text-right tabular-nums">
                        {row.deleted.toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </BreakdownRow>
        );
      })}
    </div>
  );
}

function ActivityBreakdownCard({
  title,
  overview,
  breakdowns,
  contributors,
}: {
  title: string;
  overview: { date: string }[];
  breakdowns: Breakdown[];
  contributors: Series[];
}) {
  return (
    <DashboardSection title={title}>
      <div className="min-w-0 p-3 sm:p-5">
        <ActivityChart dailyBars chartData={overview} series={breakdowns} />
      </div>
      <div className="divide-y border-t">
        {breakdowns.map((entry) => (
          <BreakdownRow
            key={entry.dataKey}
            name={entry.name}
            color={entry.color}
            total={formatDuration(
              entry.days.reduce((sum, day) => sum + day.total, 0)
            )}
          >
            <div className="grid min-w-0 gap-4 px-4 pb-4 sm:px-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
              <ul aria-label="Contributor hours" className="divide-y text-sm">
                {contributors.map((member) => (
                  <li
                    key={member.dataKey}
                    className="flex justify-between gap-3 py-2"
                  >
                    <span style={{ color: member.color }}>{member.name}</span>
                    <span className="shrink-0 tabular-nums">
                      {formatDuration(memberTotal(entry.days, member.dataKey))}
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
          </BreakdownRow>
        ))}
      </div>
    </DashboardSection>
  );
}

function MemberContributionsByProject({
  projects,
  contributors,
}: {
  projects: Breakdown[];
  contributors: Series[];
}) {
  const [projectKey, setProjectKey] = useState("");
  const project =
    projects.find(({ name }) => name === projectKey) ?? projects[0];
  if (!project) return null;
  const activity = project.days;

  return (
    <DashboardSection
      title="Member contributions by project"
      actions={
        <select
          aria-label="Project"
          className="h-8 rounded-lg border bg-background px-2 text-sm focus-visible:outline-2 focus-visible:outline-ring"
          value={project.name}
          onChange={(event) => setProjectKey(event.target.value)}
        >
          {projects.map(({ dataKey, name }) => (
            <option key={dataKey} value={name}>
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
              const seconds = memberTotal(activity, member.dataKey);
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
  summary,
  range,
  searchParams,
}: {
  summary: OrganizationSummary;
  range: Range;
  searchParams: Record<string, unknown>;
}) {
  const [dailyBars, setDailyBars] = useState(true);
  const { organization, active_seconds, ai_additions, human_additions } =
    summary;
  const {
    contributors,
    daily,
    cumulative,
    projectOverview,
    categoryOverview,
    projects,
    categories,
    totalSeconds,
    aiSeconds,
  } = useMemo(() => buildActivity(summary, range), [summary, range]);
  const activeDays = Math.max(1, daily.filter((day) => day.total > 0).length);
  const totalAdditions = ai_additions + human_additions;
  const metrics: DashboardStatsMetric[] = [
    {
      label: "Code Time",
      value: formatDuration(totalSeconds),
      detail: `Across ${contributors.length} members`,
      average: formatDuration(totalSeconds / activeDays),
    },
    {
      label: "Active Code Time",
      value: formatDuration(active_seconds),
      detail: "Estimated from writing activity",
      average: formatDuration(active_seconds / activeDays),
    },
    {
      label: "AI Usage",
      value: formatDuration(aiSeconds),
      detail: `${(totalSeconds ? (aiSeconds / totalSeconds) * 100 : 0).toFixed(1)}% of total`,
    },
    {
      label: "Lines written by AI",
      value: totalAdditions
        ? `${((ai_additions / totalAdditions) * 100).toFixed(1)}%`
        : "—",
      detail: totalAdditions
        ? `${ai_additions.toLocaleString()} AI lines added`
        : "No recorded additions",
      footer: totalAdditions
        ? `${human_additions.toLocaleString()} human lines added`
        : undefined,
    },
  ];

  return (
    <div className="main-dashboard min-w-0 space-y-4 px-3 py-4 sm:px-5 md:px-0 md:py-6">
      <h1 className="text-xl font-semibold">{organization.name}</h1>

      <DashboardStatsCards
        metrics={metrics}
        searchParams={searchParams}
        baseUrl="/dashboard"
        showToday={false}
        timeZone={summary.organization.timezone}
      />

      <DashboardSection
        title="Contributors"
        actions={
          totalSeconds > 0 && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => setDailyBars((current) => !current)}
            >
              {dailyBars ? "Cumulative lines" : "Daily activity"}
            </Button>
          )
        }
      >
        {totalSeconds > 0 && (
          <div className="min-w-0 p-3 sm:p-5">
            <ActivityChart
              dailyBars={dailyBars}
              chartData={dailyBars ? daily : cumulative}
              series={contributors}
            />
          </div>
        )}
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
              {contributors.map(({ id, dataKey, name, color }) => {
                const seconds = memberTotal(daily, dataKey);
                const days = daily.filter(
                  (day) => secondsFor(day, dataKey) > 0
                ).length;
                return (
                  <tr key={dataKey}>
                    <td className="px-2 py-3 font-medium" style={{ color }}>
                      {organization.role === "owner" ||
                      organization.role === "admin" ? (
                        <Link
                          to="/dashboard/organization/$organizationId/$memberId"
                          params={{
                            organizationId: organization.id,
                            memberId: id,
                          }}
                          search={range}
                          className="underline decoration-current/50 underline-offset-4 hover:decoration-current"
                        >
                          {name}
                        </Link>
                      ) : (
                        name
                      )}
                    </td>
                    <td className="px-2 py-3">{formatDuration(seconds)}</td>
                    <td className="px-2 py-3">
                      {formatDuration(seconds / Math.max(1, days))}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </DashboardSection>
      {totalSeconds > 0 ? (
        <>
          <ActivityBreakdownCard
            title="Organization projects"
            overview={projectOverview}
            breakdowns={projects}
            contributors={contributors}
          />
          <MemberContributionsByProject
            projects={projects}
            contributors={contributors}
          />
          <ActivityBreakdownCard
            title="Categories"
            overview={categoryOverview}
            breakdowns={categories}
            contributors={contributors}
          />
        </>
      ) : (
        <p className="rounded-xl border bg-card p-4 text-sm text-muted-foreground">
          No coding time recorded for the selected dates.
        </p>
      )}
      <DailyLineChangesChart
        range={range}
        lineChanges={summary.daily_line_changes}
      >
        <LineChangesBreakdowns contributors={summary.contributors} />
      </DailyLineChangesChart>
    </div>
  );
}
