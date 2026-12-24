import { redirect } from "@tanstack/react-router";
import { setResponseHeader } from "@tanstack/react-start/server";

import { apiFetch } from "~/lib/api";
import { ApiError } from "~/types";

import { readSessionToken } from "./session.server";

export async function authenticatedGet<T>(path: string) {
  setResponseHeader("Cache-Control", "no-store");
  const token = readSessionToken();
  if (!token) {
    throw redirect({ to: "/auth/login" });
  }

  try {
    return await apiFetch<T>(path, { headers: { token }, redirect: "error" });
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      throw redirect({ to: "/auth/login" });
    }
    throw error;
  }
}
