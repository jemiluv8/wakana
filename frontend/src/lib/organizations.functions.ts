import { redirect } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";

import {
  authenticatedGet,
  authenticatedRequest,
} from "~/lib/auth/authenticated-api.server";
import { clearInvite, readInvite } from "~/lib/auth/invitation.server";
import {
  readSessionToken,
  setDashboardWorkspace,
} from "~/lib/auth/session.server";
import type { LineChanges } from "~/lib/dashboard/insights.functions";
import {
  ApiError,
  type DurationData,
  type SummariesApiResponse,
} from "~/types";

type Organization = {
  id: string;
  slug: string;
  name: string;
  description: string;
  timezone: string;
  role: "member" | "owner" | "admin";
};
type Invitation = {
  id: string;
  email: string;
  expires_at: string;
  status: "pending" | "expired" | "declined";
};
type Member = { email: string; role: string };
type Result<T> = { data: T };
const root = "/v1/organizations";
const slug = z.string().regex(/^[a-z0-9]{3,255}$/);

export const saveDashboardWorkspace = createServerFn({ method: "POST" })
  .validator(z.union([slug, z.literal("")]))
  .handler(({ data }) => {
    if (!readSessionToken()) throw redirect({ to: "/auth/login" });
    setDashboardWorkspace(data);
  });

export const listOrganizations = createServerFn({ method: "GET" }).handler(
  async () => {
    return (await authenticatedGet<Result<Organization[]>>(root)).data;
  }
);

export type OrganizationSummary = {
  organization: Organization;
  start: string;
  end: string;
  contributors: { id: string; name: string; line_changes: LineChanges }[];
  activity: {
    date: string;
    member_id: string;
    projects: Record<string, number>;
    categories: Record<string, number>;
    seconds: number;
  }[];
  daily_line_changes: Record<string, LineChanges>;
  active_seconds: number;
  ai_additions: number;
  human_additions: number;
};

export const getOrganizationSummary = createServerFn({ method: "GET" })
  .validator(
    z.object({
      slug,
      start: z.iso.date().optional(),
      end: z.iso.date().optional(),
    })
  )
  .handler(async ({ data: { slug, start, end } }) => {
    const query = new URLSearchParams();
    if (start) query.set("start", start);
    if (end) query.set("end", end);
    return (
      await authenticatedGet<Result<OrganizationSummary>>(
        `${root}/${slug}/summary?${query}`
      )
    ).data;
  });

export const getOrganizationMemberSummary = createServerFn({ method: "GET" })
  .validator(
    z.object({
      slug,
      memberId: z.string().min(1),
      start: z.iso.date().optional(),
      end: z.iso.date().optional(),
    })
  )
  .handler(async ({ data: { slug, memberId, start, end } }) => {
    const query = new URLSearchParams();
    if (start) query.set("start", start);
    if (end) query.set("end", end);
    const response = await authenticatedGet<
      Result<{
        name: string;
        start: string;
        end: string;
        timezone: string;
        summaries: SummariesApiResponse;
        daily_line_changes: Record<string, LineChanges>;
      }>
    >(
      `${root}/${slug}/members/${encodeURIComponent(memberId)}/summary?${query}`
    );
    return response.data;
  });

export const getOrganizationMemberDurations = createServerFn({ method: "GET" })
  .validator(
    z.object({
      slug,
      memberId: z.string().min(1),
      date: z.iso.date(),
      focus: z.boolean(),
    })
  )
  .handler(({ data: { slug, memberId, date, focus } }) => {
    const query = new URLSearchParams({ date });
    if (focus) query.set("slice_by", "focus");
    return authenticatedGet<DurationData>(
      `${root}/${slug}/members/${encodeURIComponent(memberId)}/durations?${query}`
    );
  });

export const organizationDetail = createServerFn({ method: "GET" })
  .validator(slug)
  .handler(async ({ data }) => {
    const path = root + "/" + data;
    const { data: org } = await authenticatedGet<Result<Organization>>(path);
    if (org.role === "member") return { org, members: [], invitations: [] };
    const [members, invitations] = await Promise.all([
      authenticatedGet<Result<Member[]>>(path + "/members"),
      authenticatedGet<Result<Invitation[]>>(path + "/invitations"),
    ]);
    return { org, members: members.data, invitations: invitations.data };
  });

const mutation = z.discriminatedUnion("action", [
  z.object({
    action: z.literal("create"),
    name: z.string().trim().min(3).max(255),
  }),
  z.object({
    action: z.literal("timezone"),
    slug,
    timezone: z.string().trim().min(1).max(255),
  }),
  z.object({ action: z.literal("invite"), slug, email: z.email() }),
  z.object({ action: z.literal("resend"), slug, id: z.uuid() }),
]);

export const changeOrganization = createServerFn({ method: "POST" })
  .validator(mutation)
  .handler(async ({ data }) => {
    try {
      if (data.action === "create")
        await authenticatedRequest(root, { name: data.name });
      else if (data.action === "timezone")
        await authenticatedRequest(
          root + "/" + data.slug + "/timezone",
          { timezone: data.timezone },
          "PUT"
        );
      else {
        const path = root + "/" + data.slug + "/invitations";
        if (data.action === "invite")
          await authenticatedRequest(path, { email: data.email });
        else await authenticatedRequest(path + "/" + data.id + "/resend", {});
      }
      return { error: null };
    } catch (e) {
      if (!(e instanceof ApiError)) throw e;
      const messages: Record<number, string> = {
        400:
          data.action === "timezone"
            ? "Enter a valid time zone, such as UTC or Africa/Accra."
            : "Check the details and try again.",
        403: "You don’t have permission for this action.",
        404:
          data.action === "invite"
            ? "No Wakana account found for that email."
            : "This invitation is no longer available.",
        409:
          data.action === "create"
            ? "Could not create the organization. Try again."
            : "This person is already a member or has a pending invitation.",
        429: "Too many requests. Try again in a minute.",
        502: "Email delivery failed. Please try again.",
      };
      return { error: messages[e.status] ?? "Could not save changes." };
    }
  });

export const previewInvitation = createServerFn({ method: "GET" }).handler(
  async () => {
    const invite = readInvite();
    if (!invite) return null;
    try {
      const { data } = await authenticatedRequest<
        Result<{ name: string; email: string; expires_at: string }>
      >(root + "/" + invite.slug + "/invitations/preview", {
        token: invite.token,
      });
      return { ...data, key: invite.key };
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) return null;
      throw e;
    }
  }
);

export const decideInvitation = createServerFn({ method: "POST" })
  .validator(z.object({ key: z.uuid(), action: z.enum(["accept", "reject"]) }))
  .handler(async ({ data }) => {
    const invite = readInvite();
    if (!invite || invite.key !== data.key) return false;
    try {
      await authenticatedRequest(
        root + "/" + invite.slug + "/invitations/" + data.action,
        { token: invite.token }
      );
      clearInvite();
      return true;
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) return false;
      throw e;
    }
  });
export const dismissInvitation = createServerFn({ method: "POST" }).handler(
  () => {
    clearInvite();
    throw redirect({ to: "/dashboard" });
  }
);
