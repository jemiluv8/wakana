import {
  deleteCookie,
  getCookie,
  setCookie,
} from "@tanstack/react-start/server";

const cookie = "__Host-wakana_invitation";
const options = {
  httpOnly: true,
  secure: true,
  sameSite: "lax",
  path: "/",
} as const;

export function saveInvite(slug: string, token: string) {
  if (!/^[a-z0-9]{3,255}$/.test(slug) || !/^[a-f0-9]{64}$/.test(token))
    return false;
  setCookie(cookie, [slug, token, crypto.randomUUID()].join("."), {
    ...options,
    maxAge: 3600,
  });
  return true;
}
export function readInvite() {
  const [slug, token, key] = (getCookie(cookie) ?? "").split(".");
  if (!/^[a-z0-9]{3,255}$/.test(slug) || !/^[a-f0-9]{64}$/.test(token) || !key)
    return null;
  return { slug, token, key };
}
export function clearInvite() {
  deleteCookie(cookie, options);
}
