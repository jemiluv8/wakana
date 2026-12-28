import { redirect } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { setResponseHeader } from "@tanstack/react-start/server";
import { z } from "zod";

import { apiFetch } from "~/lib/api";
import { readInvite } from "~/lib/auth/invitation.server";

import {
  clearSessionCookie,
  readDashboardWorkspace,
  readSessionToken,
  setSessionCookie,
} from "./session.server";
import type { StoredAuthSession } from "./storage";

type LoginSession = Pick<StoredAuthSession, "token" | "user">;

export const requireSessionCookie = createServerFn({ method: "GET" }).handler(
  () => {
    setResponseHeader("Cache-Control", "no-store");
    if (!readSessionToken()) {
      throw redirect({ to: "/auth/login" });
    }
  }
);

export const getDashboardWorkspace = createServerFn({ method: "GET" }).handler(
  () => {
    setResponseHeader("Cache-Control", "no-store");
    return readSessionToken() ? readDashboardWorkspace() : null;
  }
);

export const verifyOtp = createServerFn({ method: "POST" })
  .validator(
    z.object({
      email: z.email(),
      otp: z.string().regex(/^[0-9]{6}$/),
      code_verifier: z.string().min(1),
    })
  )
  .handler(async ({ data }) => {
    setResponseHeader("Cache-Control", "no-store");
    const response = await apiFetch<{ data: LoginSession }>(
      "/v1/auth/otp/verify",
      {
        method: "POST",
        body: JSON.stringify(data),
        redirect: "error",
      }
    );

    if (!response.data?.token || !response.data.user) {
      throw new Error("The server did not return a session.");
    }

    setSessionCookie(response.data.token);
    // Existing direct-to-Go requests still use the browser session.
    return { ...response.data, resumeInvite: Boolean(readInvite()) };
  });

export const logout = createServerFn({ method: "POST" }).handler(() => {
  setResponseHeader("Cache-Control", "no-store");
  clearSessionCookie();
});
