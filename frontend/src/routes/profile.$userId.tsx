import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { DashboardLayout } from "~/components/layouts/dashboard-layout";
import { MainLayout } from "~/components/layouts/main-layout";
import { Badge } from "~/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card";
import { apiFetch } from "~/lib/api";
import { type ColorCategory, COLORS } from "~/lib/constants";
import { formatDayDuration, formatDayLabel } from "~/lib/dashboard/day";
import { useAuth } from "~/lib/providers/auth-provider";
import { ApiError } from "~/types";

type ActivityItem = { name: string; seconds: number };

const breakdownLabels = {
  categories: "Categories",
  languages: "Languages",
  editors: "Editors",
  operating_systems: "Operating systems",
  projects: "Projects",
};

type BreakdownKey = keyof typeof breakdownLabels;

function normalizeColorLabel(key: ColorCategory, label: string) {
  const normalized = label.trim().toLowerCase();
  if (key !== "categories") return normalized;

  return normalized === "communicating"
    ? "communication"
    : normalized.replace(/[_\s]+/g, " ");
}

function buildColorLookup(key: ColorCategory) {
  const palette: Record<string, string> = COLORS[key];
  const lookup = new Map<string, string>();

  // Resolve normalized aliases in a fixed order independent of palette order.
  for (const label of Object.keys(palette).sort()) {
    const normalized = normalizeColorLabel(key, label);
    if (!lookup.has(normalized)) lookup.set(normalized, palette[label]);
  }

  return { palette, lookup };
}

const breakdownColors = {
  categories: buildColorLookup("categories"),
  languages: buildColorLookup("languages"),
  editors: buildColorLookup("editors"),
  operating_systems: buildColorLookup("operating_systems"),
};

function breakdownColor(key: BreakdownKey, name: string) {
  if (key === "projects") return undefined;

  const { palette, lookup } = breakdownColors[key];
  if (Object.hasOwn(palette, name)) return palette[name];

  return (
    lookup.get(normalizeColorLabel(key, name)) ?? COLORS.categories.unknown
  );
}

type PublicProfile = {
  name: string;
  username: string;
  bio: string;
  github_handle: string;
  twitter_handle: string;
  linked_in_handle: string;
  email?: string;
  hireable: boolean;
  activity: {
    days: { date: string; seconds: number }[];
    breakdowns: Partial<Record<BreakdownKey, ActivityItem[]>>;
    ai_coding_percentage: number | null;
  };
};

export const Route = createFileRoute("/profile/$userId")({
  loader: async ({ params, abortController }) => {
    try {
      return await apiFetch<PublicProfile>(
        `/v1/public/profiles/${encodeURIComponent(params.userId)}`,
        { signal: abortController.signal, cache: "no-store" }
      );
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) throw notFound();
      throw error;
    }
  },
  headers: () => ({ "Cache-Control": "no-store" }),
  gcTime: 0,
  head: ({ loaderData: profile }) => ({
    meta: [
      {
        title: `${profile?.name || profile?.username || "Public profile"} | Wakana`,
      },
      ...(profile ? [] : [{ name: "robots", content: "noindex" }]),
    ],
  }),
  component: PublicProfilePage,
  notFoundComponent: UnavailableProfile,
});

function ProfileLayout({ children }: { children: ReactNode }) {
  const { isAuthenticated } = useAuth();
  const content = (
    <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-8 sm:py-12">
      {children}
    </div>
  );

  return isAuthenticated ? (
    <DashboardLayout pageTitle="Public profile">{content}</DashboardLayout>
  ) : (
    <MainLayout>{content}</MainLayout>
  );
}

function PublicProfilePage() {
  return (
    <ProfileLayout>
      <ProfileActivity profile={Route.useLoaderData()} />
    </ProfileLayout>
  );
}

function UnavailableProfile() {
  const { userId } = Route.useParams();
  const { user } = useAuth();
  const isOwnProfile = user?.id === userId;
  return (
    <ProfileLayout>
      <Card>
        <CardHeader>
          <CardTitle className="text-xl">
            <h1>
              {isOwnProfile
                ? "Your public profile is private"
                : "Public profile unavailable"}
            </h1>
          </CardTitle>
        </CardHeader>
        {isOwnProfile && (
          <CardContent>
            <Link
              to="/settings/profile"
              className="text-sm text-primary underline underline-offset-4"
            >
              Manage activity sharing
            </Link>
          </CardContent>
        )}
      </Card>
    </ProfileLayout>
  );
}

function ProfileActivity({ profile }: { profile: PublicProfile }) {
  const name = profile.name || profile.username || "Wakana user";
  const { days, breakdowns, ai_coding_percentage: aiCoding } = profile.activity;
  const total = days.reduce((seconds, day) => seconds + day.seconds, 0);
  const activeDays = days.filter((day) => day.seconds > 0).length;
  const peak = Math.max(0, ...days.map(({ seconds }) => seconds));
  const first = days.at(0);
  const last = days.at(-1);
  const firstWeekday = first
    ? (new Date(`${first.date}T00:00:00Z`).getUTCDay() + 6) % 7
    : 0;
  const socialLinks = [
    ["GitHub", "https://github.com/", profile.github_handle],
    ["X", "https://x.com/", profile.twitter_handle],
    ["LinkedIn", "https://www.linkedin.com/in/", profile.linked_in_handle],
  ];

  return (
    <>
      <header className="flex items-start gap-4 border-b pb-6">
        <div
          aria-hidden="true"
          className="grid size-14 shrink-0 place-items-center rounded-xl bg-primary/10 text-xl font-semibold text-primary"
        >
          {name.slice(0, 1).toUpperCase()}
        </div>
        <div className="min-w-0 space-y-2">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-3xl font-semibold break-words">{name}</h1>
            {profile.hireable && (
              <Badge variant="secondary">Open to work</Badge>
            )}
          </div>
          {profile.username && profile.username !== name && (
            <p className="text-sm text-muted-foreground">@{profile.username}</p>
          )}
          {profile.bio && (
            <p className="whitespace-pre-wrap break-words">{profile.bio}</p>
          )}
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
            {socialLinks.map(([label, prefix, handle]) =>
              handle ? (
                <a
                  key={label}
                  href={prefix + encodeURIComponent(handle.replace(/^@/, ""))}
                  className="hover:text-foreground hover:underline"
                >
                  {label}
                </a>
              ) : null
            )}
            {profile.email && (
              <a
                href={`mailto:${encodeURIComponent(profile.email)}`}
                className="break-all hover:text-foreground hover:underline"
              >
                {profile.email}
              </a>
            )}
          </div>
        </div>
      </header>

      <Card>
        <CardHeader>
          <CardTitle>
            <h2>Coding activity</h2>
          </CardTitle>
          {first && last && (
            <p className="text-sm text-muted-foreground">
              {formatDayLabel(first.date)} – {formatDayLabel(last.date)}
            </p>
          )}
        </CardHeader>
        <CardContent className="min-w-0 space-y-6">
          <dl className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
            {[
              ["Total time", formatDayDuration(total)],
              [
                "Daily average",
                formatDayDuration(days.length ? total / days.length : 0),
              ],
              ["Active days", activeDays],
              ["Best day", formatDayDuration(peak)],
              [
                "AI share of coding time",
                aiCoding == null ? "—" : `${Math.round(aiCoding)}%`,
              ],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className="text-sm text-muted-foreground">{label}</dt>
                <dd className="text-xl font-semibold tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
          {activeDays === 0 ? (
            <p className="text-sm text-muted-foreground">
              No coding activity in this period.
            </p>
          ) : (
            <div className="overflow-x-auto pb-2">
              <ul
                aria-label="Daily coding time"
                className="grid w-max auto-cols-[0.9rem] grid-flow-col grid-rows-7 gap-1"
              >
                {Array.from({ length: firstWeekday }, (_, index) => (
                  <li key={index} aria-hidden="true" />
                ))}
                {days.map(({ date, seconds }) => {
                  const label = `${formatDayLabel(date)}, ${formatDayDuration(seconds)}`;
                  return (
                    <li
                      key={date}
                      title={label}
                      aria-label={label}
                      className="size-[0.9rem] rounded-sm bg-muted"
                    >
                      {seconds > 0 && (
                        <div
                          className="size-full rounded-sm bg-primary"
                          style={{ opacity: 0.25 + (0.75 * seconds) / peak }}
                        />
                      )}
                    </li>
                  );
                })}
              </ul>
            </div>
          )}
        </CardContent>
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        {(Object.keys(breakdownLabels) as BreakdownKey[]).map((key) => {
          const items = breakdowns[key];
          if (!items?.length) return null;
          return (
            <Card key={key}>
              <CardHeader>
                <CardTitle>
                  <h2>{breakdownLabels[key]}</h2>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <ul className="space-y-3">
                  {items.map(({ name, seconds }) => (
                    <li key={name} className="space-y-1">
                      <div className="flex justify-between gap-3 text-sm">
                        <span className="break-all">
                          {key === "categories"
                            ? name === "ai coding"
                              ? "AI Coding"
                              : name.replace(/\b\w/g, (letter) =>
                                  letter.toUpperCase()
                                )
                            : name}
                        </span>
                        <span className="shrink-0 text-muted-foreground tabular-nums">
                          {formatDayDuration(seconds)}
                        </span>
                      </div>
                      <div
                        aria-hidden="true"
                        className="h-1.5 rounded-full bg-muted"
                      >
                        <div
                          className="h-full rounded-full bg-primary/70"
                          style={{
                            backgroundColor: breakdownColor(key, name),
                            width: `${(seconds / items[0].seconds) * 100}%`,
                          }}
                        />
                      </div>
                    </li>
                  ))}
                </ul>
              </CardContent>
            </Card>
          );
        })}
      </div>
    </>
  );
}
