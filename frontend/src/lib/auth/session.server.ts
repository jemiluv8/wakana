import {
  deleteCookie,
  getCookie,
  setCookie,
} from "@tanstack/react-start/server";

const SESSION_COOKIE = "__Host-wakana_session";
const WORKSPACE_COOKIE = "__Host-wakana_dashboard";
const cookieOptions = {
  httpOnly: true,
  secure: true,
  sameSite: "lax",
  path: "/",
} as const;

export function readSessionToken() {
  return getCookie(SESSION_COOKIE);
}

export function setSessionCookie(token: string) {
  deleteCookie(WORKSPACE_COOKIE, cookieOptions);
  setCookie(SESSION_COOKIE, token, {
    ...cookieOptions,
    // Match the login JWT lifetime in Go's helpers/http.go.
    maxAge: 24 * 60 * 60,
  });
}

export function clearSessionCookie() {
  deleteCookie(SESSION_COOKIE, cookieOptions);
  deleteCookie(WORKSPACE_COOKIE, cookieOptions);
}

export function readDashboardWorkspace() {
  const value = getCookie(WORKSPACE_COOKIE);
  return value === "-" ? "" : (value ?? null);
}

export function setDashboardWorkspace(organization: string) {
  setCookie(WORKSPACE_COOKIE, organization || "-", cookieOptions);
}
