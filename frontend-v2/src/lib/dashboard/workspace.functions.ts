import { notFound } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";

import type { ProjectsApiResponse } from "~/components/custom/projects/projects-table";
import { authenticatedGet } from "~/lib/auth/authenticated-api.server";
import { ApiError, type Client, type Invoice } from "~/types";

export const getProjects = createServerFn({ method: "GET" })
  .validator(z.object({ q: z.string() }))
  .handler(({ data }) =>
    authenticatedGet<ProjectsApiResponse>(
      `/v1/users/current/projects?${new URLSearchParams(data)}`,
    ),
  );

export const getClients = createServerFn({ method: "GET" }).handler(() =>
  authenticatedGet<{ data: Client[] }>("/v1/users/current/clients"),
);

export const getInvoices = createServerFn({ method: "GET" }).handler(() =>
  authenticatedGet<{ data: Invoice[] }>("/v1/users/current/invoices"),
);

export const getInvoice = createServerFn({ method: "GET" })
  .validator(
    z.object({
      id: z
        .string()
        .min(1)
        .refine((id) => id !== "." && id !== ".."),
    }),
  )
  .handler(async ({ data: { id } }) => {
    try {
      return await authenticatedGet<{ data: Invoice }>(
        `/v1/users/current/invoices/${encodeURIComponent(id)}`,
      );
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) throw notFound();
      throw error;
    }
  });
