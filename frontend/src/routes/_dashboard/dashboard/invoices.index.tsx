import { createFileRoute } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { Suspense, useState } from "react";

import { Spinner } from "~/components/custom/spinner/spinner";
import { InvoicesList } from "~/components/invoices/InvoicesList";
import { Button } from "~/components/ui/button";
import {
  clientsQueryOptions,
  invoicesQueryOptions,
} from "~/lib/dashboard/workspace-queries";

export const Route = createFileRoute("/_dashboard/dashboard/invoices/")({
  loader: async ({ context: { queryClient } }) => {
    await Promise.all([
      queryClient.ensureQueryData(clientsQueryOptions),
      queryClient.ensureQueryData(invoicesQueryOptions),
    ]);
    return Date.now();
  },
  pendingComponent: Spinner,
  component: InvoicesPage,
});

function InvoicesPage() {
  const asOf = Route.useLoaderData();
  const [createOpen, setCreateOpen] = useState(false);

  return (
    <div className="my-6">
      <div className="mb-5 flex items-center justify-between gap-4">
        <h1 className="text-4xl">Invoices</h1>
        <Button
          type="button"
          className="gap-2 whitespace-nowrap"
          onClick={() => setCreateOpen(true)}
        >
          <Plus className="size-4" />
          Create Invoice
        </Button>
      </div>
      <Suspense fallback={<Spinner />}>
        <InvoicesList
          asOf={asOf}
          createOpen={createOpen}
          setCreateOpen={setCreateOpen}
        />
      </Suspense>
    </div>
  );
}
