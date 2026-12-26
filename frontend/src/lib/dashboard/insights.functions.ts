import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";

import type { ActivityDay } from "~/components/charts/activity-timeline";
import { authenticatedGet } from "~/lib/auth/authenticated-api.server";

export type LineChanges = {
  ai_additions: number;
  ai_deletions: number;
  human_additions: number;
  human_deletions: number;
};

export type InsightsActivity = {
  days: ActivityDay[];
  breakdowns: Record<string, { name: string; seconds: number }[]>;
  ai_coding_percentage: number | null;
  daily_categories: Record<string, Record<string, number>>;
  daily_line_changes: Record<string, LineChanges>;
};

export const getInsights = createServerFn({ method: "GET" }).handler(() =>
  authenticatedGet<InsightsActivity>("/v1/insights")
);

const dailyLineChangesRange = z.object({
  start: z.iso.date(),
  end: z.iso.date(),
  project: z.string().min(1).optional(),
});

export type DailyLineChangesRange = z.infer<typeof dailyLineChangesRange>;

export const getDailyLineChanges = createServerFn({ method: "GET" })
  .validator(dailyLineChangesRange)
  .handler(({ data: { start, end, project } }) => {
    const query = new URLSearchParams({ start, end });
    if (project !== undefined) query.set("project", project);
    return authenticatedGet<Record<string, LineChanges>>(
      `/v1/insights/line-changes?${query}`
    );
  });
