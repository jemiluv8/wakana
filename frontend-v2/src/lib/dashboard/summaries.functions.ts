import { redirect } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { setResponseHeader } from "@tanstack/react-start/server";
import { z } from "zod";

import { apiFetch } from "~/lib/api";
import { readSessionToken } from "~/lib/auth/session.server";
import { ApiError, type SummariesApiResponse } from "~/types";

export const getDashboardSummaries = createServerFn({ method: "GET" })
  .validator(z.object({ start: z.iso.date(), end: z.iso.date() }))
  .handler(async ({ data }) => {
    setResponseHeader("Cache-Control", "no-store");
    const token = readSessionToken();
    if (!token) {
      throw redirect({ to: "/auth/login" });
    }

    try {
      return await apiFetch<SummariesApiResponse>(
        `/v1/users/current/summaries?${new URLSearchParams(data)}`,
        { headers: { token }, redirect: "error" },
      );
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        throw redirect({ to: "/auth/login" });
      }
      throw error;
    }
  });
