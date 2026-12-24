import { createFileRoute } from "@tanstack/react-router";
import { Suspense } from "react";

import { ClientsList } from "~/components/clients/ClientsList";
import { Spinner } from "~/components/custom/spinner/spinner";
import {
  clientsQueryOptions,
  projectsQueryOptions,
} from "~/lib/dashboard/workspace-queries";

export const Route = createFileRoute("/_dashboard/dashboard/clients")({
  loader: async ({ context: { queryClient } }) => {
    await Promise.all([
      queryClient.ensureQueryData(clientsQueryOptions),
      queryClient.ensureQueryData(projectsQueryOptions()),
    ]);
    return Date.now();
  },
  pendingComponent: Spinner,
  head: () => ({
    meta: [
      { title: "Clients" },
      {
        name: "description",
        content: "Wakana clients, manage your freelance clients.",
      },
    ],
  }),
  component: ClientsPage,
});

function ClientsPage() {
  const asOf = Route.useLoaderData();
  return (
    <div className="my-6">
      <div className="mb-5 flex items-center justify-start">
        <h1 className="text-4xl">Clients</h1>
      </div>
      <Suspense fallback={<Spinner />}>
        <ClientsList asOf={asOf} />
      </Suspense>
    </div>
  );
}
