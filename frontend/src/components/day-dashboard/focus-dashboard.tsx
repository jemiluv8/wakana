import { Link } from "@tanstack/react-router";
import { ChevronDown, GitBranch, Timer, X, Zap } from "lucide-react";
import { Dialog } from "radix-ui";
import { Fragment, useMemo, useRef, useState } from "react";

import { Badge } from "~/components/ui/badge";
import { Button } from "~/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu";
import { categoryColor } from "~/lib/constants";
import {
  formatDayDuration as duration,
  formatDayLabel,
} from "~/lib/dashboard/day";
import type { TimeEntry } from "~/types";

import { dayCard as card } from "./day-card";
import { DaySwitcher, type MemberDayParams } from "./day-switcher";

const muted = "text-xs text-muted-foreground";
const number = "font-mono text-xs tabular-nums";
const panel = "rounded-md border bg-muted/50";
const heading = "text-sm font-semibold";

function known(value?: string) {
  return value?.toLowerCase() === "unknown" ? undefined : value || undefined;
}

function branchName(entry: TimeEntry) {
  return known(entry.branch) ?? "No branch";
}

function categoryName(entry: TimeEntry) {
  const name = entry.category?.toLowerCase().replaceAll("_", " ");
  if (name === "communicating") return "communication";
  return name || "unknown";
}

function categoryLabel(category: string) {
  if (category === "ai coding") return "AI Coding";
  if (category === "communication") return "Communicating";
  return category.replace(/\b\w/g, (letter) => letter.toUpperCase());
}

function sumBy(entries: TimeEntry[], nameOf: (entry: TimeEntry) => string) {
  const totals = new Map<string, number>();
  for (const entry of entries) {
    const name = nameOf(entry);
    totals.set(name, (totals.get(name) ?? 0) + entry.duration);
  }
  return [...totals].sort((a, b) => b[1] - a[1]);
}

function entityName(entry: TimeEntry) {
  return known(entry.entity) ?? known(entry.project) ?? "Unknown activity";
}

function streakLabel(entry: TimeEntry) {
  const entity = entityName(entry);
  const project = known(entry.project);
  const windowsPath = /^(?:[a-z]:[/\\]|\\\\)/i.test(entity);
  if (!project || (!windowsPath && !entity.startsWith("/"))) return entity;

  const parts = entity.split(windowsPath ? /[/\\]+/ : /\/+/);
  const projectIndex = parts.indexOf(project);
  return projectIndex === -1
    ? entity
    : parts.slice(projectIndex + 1).join("/") || entity;
}

function getMetrics(entries: TimeEntry[]) {
  const total = entries.reduce((sum, entry) => sum + entry.duration, 0);
  const streaks = [...entries]
    .sort((a, b) => b.duration - a.duration)
    .slice(0, 4);
  const categoryTotals = sumBy(entries, categoryName);
  const manual = categoryTotals.find(([name]) => name === "coding")?.[1] ?? 0;
  const ai = categoryTotals.find(([name]) => name === "ai coding")?.[1] ?? 0;
  const entities = new Set<string>();
  let branchSwitches = 0;
  let contextSwitches = 0;

  entries.forEach((entry, index) => {
    if (known(entry.entity)) {
      entities.add(JSON.stringify([entry.project, entry.entity]));
    }
    const previous = entries[index - 1];
    if (!previous) return;
    const branchChanged =
      branchName(previous) !== branchName(entry) ||
      previous.project !== entry.project;
    if (branchChanged) branchSwitches++;
    if (
      branchChanged ||
      previous.entity !== entry.entity ||
      previous.editor !== entry.editor
    ) {
      contextSwitches++;
    }
  });

  const switchRate = total ? contextSwitches / (total / 60) : 0;
  const depth = Math.min(100, ((streaks[0]?.duration ?? 0) / (25 * 60)) * 100);
  const discipline = 100 / (1 + switchRate * 10);
  const manualShare = manual + ai > 0 ? (manual / (manual + ai)) * 100 : null;
  const score = Math.round(
    manualShare === null
      ? (depth + discipline) / 2
      : (depth + discipline + manualShare) / 3
  );

  return {
    total,
    streaks,
    categoryTotals,
    entities: entities.size,
    branchSwitches,
    switchRate,
    depth,
    discipline,
    manualShare,
    score,
  };
}

function CategoryDot({ category }: { category: string }) {
  return (
    <span
      aria-hidden="true"
      className="size-2 shrink-0 rounded-full"
      style={{ backgroundColor: categoryColor(category) }}
    />
  );
}

type FocusDayData = {
  entries: TimeEntry[];
  timezone: string;
  canGoNext: boolean;
};

export function FocusDashboard({
  date,
  data,
  member,
}: {
  date: string;
  data: FocusDayData;
  member?: MemberDayParams;
}) {
  const [branch, setBranch] = useState<string | null>(null);
  const [inspected, setInspected] = useState<TimeEntry | null>(null);
  const [activity, setActivity] = useState<TimeEntry | null>(null);
  const activityTrigger = useRef<HTMLButtonElement>(null);
  const entries = useMemo(
    () =>
      data.entries
        .filter((entry) => entry.duration > 0)
        .sort((a, b) => a.time - b.time),
    [data.entries]
  );
  const branches = sumBy(entries, branchName);
  const branchLabel = branch ?? "All branches";
  const active =
    branch === null
      ? entries
      : entries.filter((entry) => branchName(entry) === branch);
  const allTime = branches.reduce((sum, [, seconds]) => sum + seconds, 0);
  const metrics = getMetrics(active);
  const projects = sumBy(active, (entry) => entry.project).filter(([project]) =>
    known(project)
  );
  const languages = sumBy(active, (entry) => entry.language ?? "")
    .filter(([name]) => known(name))
    .slice(0, 5);
  const editors = sumBy(
    active,
    (entry) => known(entry.editor) ?? "Unknown editor"
  );

  const dayLabel = formatDayLabel(date);
  const clock = new Intl.DateTimeFormat("en-US", {
    timeZone: data.timezone,
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  const time = (seconds: number) => clock.format(seconds * 1000);
  const range = (entry: TimeEntry) =>
    `${time(entry.time)} – ${time(entry.time + entry.duration)}`;
  const start = entries[0]?.time ?? 0;
  const end = entries.reduce(
    (latest, entry) => Math.max(latest, entry.time + entry.duration),
    start
  );
  const windowSeconds = Math.max(1, end - start);
  const activeEnd = active.reduce(
    (latest, entry) => Math.max(latest, entry.time + entry.duration),
    start
  );
  const inspectedEntry =
    inspected && active.includes(inspected) ? inspected : null;
  const peak = metrics.streaks[0];
  const visibleCategories = sumBy(entries, categoryName);

  return (
    <div className="w-full min-w-0 space-y-6 px-4 py-5">
      <section
        aria-label="Session date and branch"
        className="flex min-w-0 items-center gap-2 whitespace-nowrap sm:gap-3"
      >
        <DaySwitcher
          date={date}
          totalSeconds={metrics.total}
          canGoNext={data.canGoNext}
          to="/dashboard/day/focus/$date"
          compact
          member={member}
        />
        <Link
          {...(member
            ? ({
                to: "/dashboard/organization/$organizationId/$memberId/day/$date",
                params: { ...member, date },
                search: {},
              } as const)
            : { to: "/dashboard/day/$date", params: { date } })}
          className="shrink-0 text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:underline sm:text-sm"
        >
          Day view
        </Link>

        {branches.length > 0 && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                type="button"
                variant={branch === null ? "outline" : "secondary"}
                size="sm"
                className="ml-auto min-w-0 max-w-64 gap-1.5 rounded-full px-2 sm:px-3"
                aria-label={`Filter by branch: ${branchLabel}`}
                title={branchLabel}
              >
                <GitBranch aria-hidden="true" />
                <span className="hidden truncate sm:block">{branchLabel}</span>
                <ChevronDown aria-hidden="true" className="hidden sm:block" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align="end"
              className="w-80 max-w-(--radix-dropdown-menu-content-available-width)"
            >
              <DropdownMenuRadioGroup
                aria-label="Filter by branch"
                value={branch === null ? "all" : `branch:${branch}`}
                onValueChange={(value) => {
                  setBranch(
                    value === "all" ? null : value.slice("branch:".length)
                  );
                  setInspected(null);
                }}
              >
                <DropdownMenuRadioItem value="all">
                  All branches ({duration(allTime)})
                </DropdownMenuRadioItem>
                {branches.map(([name]) => (
                  <DropdownMenuRadioItem key={name} value={`branch:${name}`}>
                    <span className="min-w-0 font-mono wrap-anywhere">
                      {name}
                    </span>
                  </DropdownMenuRadioItem>
                ))}
              </DropdownMenuRadioGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </section>

      {!peak ? (
        <div
          className={`${card} grid min-h-56 place-content-center text-center`}
        >
          <Timer
            className="mx-auto size-7 text-muted-foreground"
            aria-hidden="true"
          />
          <h2 className={heading}>No focus activity recorded</h2>
          <p className={muted}>
            There are no tracked activity blocks for {dayLabel}.
          </p>
        </div>
      ) : (
        <>
          <section
            aria-label="Focus overview"
            className="grid gap-4 xl:grid-cols-12"
          >
            <article
              className={`${card} flex flex-col justify-between xl:col-span-4`}
            >
              <header className="flex items-start justify-between gap-2">
                <div>
                  <h2 className={heading}>Focus Score</h2>
                  {projects.length > 0 && (
                    <p className={muted}>
                      {projects.length === 1
                        ? projects[0][0]
                        : `${projects.length} projects`}
                    </p>
                  )}
                </div>
                <Badge variant="secondary">
                  {metrics.score >= 70
                    ? "Steady Focus"
                    : metrics.score >= 40
                      ? "Mixed Focus"
                      : "Fragmented Focus"}
                </Badge>
              </header>
              <div className="flex items-center gap-4">
                <div className="relative grid size-24 shrink-0 place-items-center">
                  <svg
                    viewBox="0 0 100 100"
                    className="absolute inset-0 size-full -rotate-90"
                    aria-hidden="true"
                  >
                    <circle
                      cx="50"
                      cy="50"
                      r="42"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="8"
                      className="text-muted"
                    />
                    <circle
                      cx="50"
                      cy="50"
                      r="42"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="8"
                      strokeLinecap="round"
                      pathLength="100"
                      strokeDasharray={`${metrics.score} 100`}
                      className="text-primary"
                    />
                  </svg>
                  <div className="text-center">
                    <div className="font-default text-3xl tabular-nums">
                      {metrics.score}
                    </div>
                    <div className={muted}>/ 100</div>
                  </div>
                </div>
                <div className="min-w-0 flex-1 space-y-2">
                  {(
                    [
                      ["Streak Depth", metrics.depth, "bg-primary"],
                      [
                        "Switch Discipline",
                        metrics.discipline,
                        "bg-primary/70",
                      ],
                      ["Manual vs. AI", metrics.manualShare, "bg-primary/50"],
                    ] as const
                  ).map(([label, value, color]) => (
                    <div key={label} className="space-y-1">
                      <div className={`flex justify-between gap-2 ${muted}`}>
                        <span>{label}</span>
                        <span className={number}>
                          {value === null ? "—" : `${Math.round(value)}%`}
                        </span>
                      </div>
                      <div
                        aria-hidden="true"
                        className="h-1.5 overflow-hidden rounded-full bg-muted"
                      >
                        <div
                          className={`h-full rounded-full ${color}`}
                          style={{ width: `${value ?? 0}%` }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              </div>
              <details className={muted}>
                <summary className="cursor-pointer">
                  How the score is calculated
                </summary>
                <p className="mt-2">
                  The score averages streak depth against a 25-minute block,
                  switch discipline from the rate of context changes, and the
                  manual share of coding time when coding is present. Switch
                  discipline is 100 divided by one plus the number of switches
                  per ten active minutes.
                </p>
              </details>
              <footer
                className={`flex flex-wrap justify-between gap-2 border-t pt-2 ${number} text-muted-foreground`}
              >
                <span>
                  {time(active[0].time)} – {time(activeEnd)} · {data.timezone}
                </span>
                <span>
                  {Math.round(metrics.total).toLocaleString("en-US")}s active
                </span>
              </footer>
            </article>

            <article
              className={`${card} flex flex-col justify-between xl:col-span-8`}
            >
              <header className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className={heading}>Session Focus Timeline</h2>
                  <p className={muted}>
                    Select a block to see its activity details.
                  </p>
                </div>
                <div className={`flex flex-wrap gap-x-3 gap-y-1 ${muted}`}>
                  {visibleCategories.map(([name]) => (
                    <span
                      key={name}
                      className="inline-flex items-center gap-1.5"
                    >
                      <CategoryDot category={name} />
                      {categoryLabel(name)}
                    </span>
                  ))}
                </div>
              </header>

              <div className="space-y-2">
                <div
                  aria-hidden="true"
                  className={`flex justify-between px-2 ${number} text-muted-foreground`}
                >
                  {[0, 0.25, 0.5, 0.75, 1].map((position) => (
                    <span
                      key={position}
                      className={
                        position === 0.25 || position === 0.75
                          ? "hidden sm:inline"
                          : undefined
                      }
                    >
                      {time(start + (end - start) * position)}
                    </span>
                  ))}
                </div>
                {branches.map(([name, seconds]) => {
                  const selected = branch === null || branch === name;
                  return (
                    <div
                      key={name}
                      className={`${panel} space-y-1.5 p-2 transition-opacity ${selected ? "" : "opacity-40"}`}
                    >
                      <div className={`flex justify-between gap-2 ${number}`}>
                        <span className="break-all">{name}</span>
                        <span className="shrink-0 text-muted-foreground">
                          {duration(seconds)}
                        </span>
                      </div>
                      <div className="relative h-8 rounded bg-background">
                        {entries
                          .filter((entry) => branchName(entry) === name)
                          .map((entry, index) => (
                            <button
                              key={index}
                              type="button"
                              disabled={!selected}
                              aria-haspopup="dialog"
                              aria-label={`${entityName(entry)}, ${categoryLabel(categoryName(entry))}, ${range(entry)}, ${duration(entry.duration)}`}
                              className="absolute inset-y-0.5 min-w-px cursor-pointer rounded-sm hover:brightness-125 focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-ring disabled:cursor-default"
                              style={{
                                left: `${((entry.time - start) / windowSeconds) * 100}%`,
                                width: `${(entry.duration / windowSeconds) * 100}%`,
                                backgroundColor: categoryColor(
                                  categoryName(entry)
                                ),
                              }}
                              onMouseEnter={() =>
                                selected && setInspected(entry)
                              }
                              onFocus={() => setInspected(entry)}
                              onClick={(event) => {
                                activityTrigger.current = event.currentTarget;
                                setInspected(entry);
                                setActivity(entry);
                              }}
                            />
                          ))}
                      </div>
                    </div>
                  );
                })}
              </div>

              <footer
                aria-live="polite"
                className={`${panel} flex flex-wrap items-center justify-between gap-2 px-3 py-2 ${number}`}
              >
                <span className="flex min-w-0 items-center gap-2 break-all">
                  <Zap className="size-4 shrink-0" aria-hidden="true" />
                  {inspectedEntry
                    ? `${entityName(inspectedEntry)} · ${categoryLabel(categoryName(inspectedEntry))}`
                    : `Peak unbroken window · ${entityName(peak)}`}
                </span>
                <span className="text-muted-foreground">
                  {range(inspectedEntry ?? peak)} ·{" "}
                  {duration((inspectedEntry ?? peak).duration)} ·{" "}
                  {branchName(inspectedEntry ?? peak)}
                </span>
              </footer>
            </article>
          </section>

          <section
            aria-label="Focus breakdown"
            className="grid gap-4 lg:grid-cols-3"
          >
            <article className={`${card} flex flex-col`}>
              <header className="flex items-center justify-between gap-2">
                <h2 className={heading}>Work Mode Split</h2>
                <span className={`${number} text-muted-foreground`}>
                  {duration(metrics.total)}
                </span>
              </header>
              <div
                aria-hidden="true"
                className="flex h-3 overflow-hidden rounded-full bg-muted"
              >
                {metrics.categoryTotals.map(([name, seconds]) => (
                  <span
                    key={name}
                    style={{
                      width: `${(seconds / metrics.total) * 100}%`,
                      backgroundColor: categoryColor(name),
                    }}
                  />
                ))}
              </div>
              <ul className="grow space-y-2">
                {metrics.categoryTotals.map(([name, seconds]) => {
                  const share = (seconds / metrics.total) * 100;
                  return (
                    <li
                      key={name}
                      className="flex justify-between gap-2 text-sm"
                    >
                      <span className="inline-flex items-center gap-2">
                        <CategoryDot category={name} />
                        {name === "coding"
                          ? "Manual Coding"
                          : categoryLabel(name)}
                      </span>
                      <span
                        className={`${number} shrink-0 text-muted-foreground`}
                      >
                        {duration(seconds)} ·{" "}
                        {share < 1 ? "<1" : Math.round(share)}%
                      </span>
                    </li>
                  );
                })}
              </ul>
              {languages.length > 0 && (
                <footer
                  aria-label="Top languages"
                  className="flex flex-wrap gap-1.5 border-t pt-2"
                >
                  {languages.map(([language, seconds]) => (
                    <Badge
                      key={language}
                      variant="secondary"
                      className={number}
                    >
                      {language} {duration(seconds)}
                    </Badge>
                  ))}
                </footer>
              )}
            </article>

            <article className={`${card} flex flex-col`}>
              <header className="flex items-center justify-between gap-2">
                <h2 className={heading}>Context Switching</h2>
                <span className={`${number} text-muted-foreground`}>
                  {metrics.switchRate.toFixed(2)} / min
                </span>
              </header>
              <dl className="grid grow auto-rows-max grid-cols-2 gap-2">
                <div className={`${panel} space-y-1 p-3`}>
                  <dt className={muted}>Branch Switches</dt>
                  <dd className="font-default text-2xl">
                    {metrics.branchSwitches}
                  </dd>
                  <dd className={muted}>
                    {branch === null ? branches.length : 1} branch lanes
                  </dd>
                </div>
                <div className={`${panel} space-y-1 p-3`}>
                  <dt className={muted}>Unique Entities</dt>
                  <dd className="font-default text-2xl">{metrics.entities}</dd>
                  <dd className={muted}>{active.length} activity blocks</dd>
                </div>
              </dl>
              <dl className="space-y-1 border-t pt-2">
                {editors.map(([editor, seconds], index) => (
                  <div key={editor} className="flex justify-between gap-2">
                    <dt className={muted}>
                      {index === 0 ? "Editor Lock" : "Other Context"}
                    </dt>
                    <dd className={`${number} text-right`}>
                      {editor} {Math.round((seconds / metrics.total) * 100)}%
                    </dd>
                  </div>
                ))}
              </dl>
            </article>

            <article className={card}>
              <header className="flex items-center justify-between gap-2">
                <h2 className={heading}>Top Uninterrupted Streaks</h2>
                <span className={`${number} shrink-0 text-muted-foreground`}>
                  Max {duration(peak.duration)}
                </span>
              </header>
              <ul className="space-y-2">
                {metrics.streaks.map((entry, index) => (
                  <li
                    key={index}
                    className={`${panel} flex items-center justify-between gap-2 px-3 py-2`}
                  >
                    <div className="min-w-0">
                      <div
                        title={entityName(entry)}
                        className={`${number} truncate`}
                      >
                        {streakLabel(entry)}
                      </div>
                      <div className={`flex items-center gap-1.5 ${muted}`}>
                        <CategoryDot category={categoryName(entry)} />
                        <span className="truncate">
                          {categoryLabel(categoryName(entry))} ·{" "}
                          {branchName(entry)}
                        </span>
                      </div>
                    </div>
                    <span className={`${number} shrink-0`}>
                      {duration(entry.duration)}
                    </span>
                  </li>
                ))}
              </ul>
            </article>
          </section>
        </>
      )}

      <Dialog.Root
        open={activity !== null}
        onOpenChange={(open) => {
          if (!open) setActivity(null);
        }}
      >
        <Dialog.Portal>
          <Dialog.Overlay className="fixed inset-0 z-50 bg-black/60" />
          <Dialog.Content
            className="fixed top-1/2 left-1/2 z-50 max-h-[calc(100dvh-2rem)] w-11/12 max-w-md -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl border bg-popover p-5 text-popover-foreground shadow-xl"
            onCloseAutoFocus={(event) => {
              event.preventDefault();
              activityTrigger.current?.focus();
            }}
          >
            {activity && (
              <FocusActivityDetails entry={activity} timezone={data.timezone} />
            )}
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </div>
  );
}

function FocusActivityDetails({
  entry,
  timezone,
}: {
  entry: TimeEntry;
  timezone: string;
}) {
  const title = entityName(entry);
  const category = categoryName(entry);
  const clock = new Intl.DateTimeFormat("en-US", {
    timeZone: timezone,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  });
  const start = clock.format(entry.time * 1000);
  const end = clock.format((entry.time + entry.duration) * 1000);
  const details = [
    ["Project", entry.project === title ? undefined : known(entry.project)],
    ["Branch", branchName(entry)],
    ["Editor", known(entry.editor)],
    ["Language", known(entry.language)],
    ["Machine", known(entry.machine)],
    ["Operating system", known(entry.operating_system)],
  ];

  return (
    <>
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1 space-y-2">
          <Dialog.Title className="font-mono text-base font-semibold wrap-anywhere">
            {title}
          </Dialog.Title>
          <Dialog.Description className="flex items-center gap-2 text-sm text-muted-foreground">
            <CategoryDot category={category} />
            {categoryLabel(category)}
          </Dialog.Description>
        </div>
        <Dialog.Close asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label="Close activity details"
          >
            <X aria-hidden="true" />
          </Button>
        </Dialog.Close>
      </div>

      <dl className="mt-4 grid grid-cols-[7rem_minmax(0,1fr)] gap-x-2 gap-y-2.5 border-t pt-4 text-sm">
        <dt className="text-muted-foreground">Time range</dt>
        <dd>
          <span className="font-mono tabular-nums">
            {start} – {end}
          </span>
          <span className="block text-xs text-muted-foreground">
            {timezone}
          </span>
        </dd>
        <dt className="text-muted-foreground">Duration</dt>
        <dd className="font-mono tabular-nums">
          {entry.duration < 1 ? "<1s" : duration(entry.duration)}
        </dd>
        {details
          .filter(([, value]) => value)
          .map(([label, value]) => (
            <Fragment key={label}>
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="wrap-anywhere">{value}</dd>
            </Fragment>
          ))}
      </dl>
    </>
  );
}
