import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";

import { authenticatedGet } from "~/lib/auth/authenticated-api.server";
import type { SummariesApiResponse } from "~/types";

const summaryRange = z.object({ start: z.iso.date(), end: z.iso.date() });

function readSummaries({
  start,
  end,
  project,
}: z.infer<typeof summaryRange> & { project?: string }) {
  const search = new URLSearchParams({ start, end });
  if (project !== undefined) search.set("project", project);

  return authenticatedGet<SummariesApiResponse>(
    `/v1/users/current/summaries?${search}`,
  );
}

export const getDashboardSummaries = createServerFn({ method: "GET" })
  .validator(summaryRange.extend({ project: z.string().optional() }))
  .handler(({ data }) => readSummaries(data));

export const getProjectLanguages = createServerFn({ method: "GET" })
  .validator(summaryRange.extend({ project: z.string().min(1) }))
  .handler(async ({ data }) => {
    const summaries = await readSummaries(data);
    return [
      ...new Set(
        summaries.data
          .flatMap((day) => day.languages.map((language) => language.name))
          .filter((name) => name.toLowerCase() !== "unknown"),
      ),
    ].slice(0, 5);
  });
