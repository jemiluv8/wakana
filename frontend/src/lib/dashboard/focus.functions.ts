import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";

import { authenticatedGet } from "~/lib/auth/authenticated-api.server";
import { todayInTimezone } from "~/lib/dashboard/day";
import type { DurationData } from "~/types";

export const getFocusDay = createServerFn({ method: "GET" })
  .validator(z.iso.date())
  .handler(async ({ data: date }) => {
    const search = new URLSearchParams({ date, slice_by: "focus" });
    const response = await authenticatedGet<DurationData>(
      `/v1/users/current/durations?${search}`,
    );
    if (!Array.isArray(response.data)) {
      throw new Error("Could not load focus activity.");
    }

    const timezone = response.timezone || "UTC";
    return {
      entries: response.data,
      timezone,
      canGoNext: date < todayInTimezone(timezone),
    };
  });
