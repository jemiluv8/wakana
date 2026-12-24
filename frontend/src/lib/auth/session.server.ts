import {
  deleteCookie,
  getCookie,
  setCookie,
} from "@tanstack/react-start/server";

const SESSION_COOKIE = "__Host-wakana_session";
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
  setCookie(SESSION_COOKIE, token, {
    ...cookieOptions,
    // Match the login JWT lifetime in Go's helpers/http.go.
    maxAge: 24 * 60 * 60,
  });
}

export function clearSessionCookie() {
  deleteCookie(SESSION_COOKIE, cookieOptions);
}
