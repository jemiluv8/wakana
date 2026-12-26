import { createServerFn } from "@tanstack/react-start";
import {
  deleteCookie,
  getCookie,
  setCookie,
  setResponseHeader,
} from "@tanstack/react-start/server";
import { z } from "zod";

import { apiFetch } from "~/lib/api";
import { readInvite } from "~/lib/auth/invitation.server";
import { setSessionCookie } from "~/lib/auth/session.server";
import type { StoredAuthSession } from "~/lib/auth/storage";

import { PKCEGenerator } from "./pkce";

const clientId = import.meta.env.VITE_GOOGLE_CLIENT_ID;
const redirectUri = import.meta.env.VITE_GOOGLE_REDIRECT_URI;
const stateCookie = "__Host-wakana_google_oauth";
const cookieOptions = {
  httpOnly: true,
  secure: true,
  sameSite: "lax",
  path: "/",
} as const;

export const startGoogleLogin = createServerFn({ method: "POST" }).handler(
  async () => {
    setResponseHeader("Cache-Control", "no-store");
    if (!clientId || !redirectUri) {
      throw new Error("Google sign-in is unavailable.");
    }

    const state = crypto.randomUUID();
    const { code_verifier, code_challenge, challenge_method } =
      await new PKCEGenerator().generatePKCE();
    setCookie(stateCookie, `${state}.${code_verifier}`, {
      ...cookieOptions,
      maxAge: 10 * 60,
    });

    const url = new URL("https://accounts.google.com/o/oauth2/v2/auth");
    url.search = new URLSearchParams({
      client_id: clientId,
      redirect_uri: redirectUri,
      response_type: "code",
      scope: "openid email profile",
      state,
      code_challenge,
      code_challenge_method: challenge_method,
    }).toString();
    return url.href;
  }
);

export const verifyGoogleLogin = createServerFn({ method: "POST" })
  .validator(z.object({ code: z.string().min(1).max(4096), state: z.uuid() }))
  .handler(async ({ data }) => {
    setResponseHeader("Cache-Control", "no-store");
    const [state, codeVerifier] = (getCookie(stateCookie) ?? "").split(".");
    if (state !== data.state || !codeVerifier) {
      throw new Error("This Google sign-in has expired. Please try again.");
    }
    deleteCookie(stateCookie, cookieOptions);

    const response = await apiFetch<{
      data: Pick<StoredAuthSession, "token" | "user">;
    }>("/v1/auth/oauth/google", {
      method: "POST",
      body: JSON.stringify({ code: data.code, code_verifier: codeVerifier }),
      redirect: "error",
    });

    if (!response.data?.token || !response.data.user) {
      throw new Error("The server did not return a session.");
    }

    setSessionCookie(response.data.token);
    return { ...response.data, resumeInvite: Boolean(readInvite()) };
  });
