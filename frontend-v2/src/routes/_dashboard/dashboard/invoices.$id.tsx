import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import {
  createFileRoute,
  ErrorComponent,
  Link,
  useNavigate,
} from "@tanstack/react-router";

import { NotFound } from "~/components/NotFound";
import { Spinner } from "~/components/custom/spinner/spinner";
import { InvoiceManager } from "~/components/invoices/invoice-manager";
import {
  invoiceQueryOptions,
  invoicesQueryOptions,
} from "~/lib/dashboard/workspace-queries";

export const Route = createFileRoute("/_dashboard/dashboard/invoices/$id")({
  loader: async ({ context: { queryClient }, params: { id } }) => {
    await queryClient.ensureQueryData(invoiceQueryOptions(id));
    return Date.now();
  },
  pendingComponent: Spinner,
  notFoundComponent: () => <NotFound>Invoice not found</NotFound>,
  errorComponent: InvoiceError,
  component: InvoiceDetailPage,
});

function InvoiceError({ error }: { error: Error }) {
  return (
    <div className="space-y-2 p-2">
      <p className="text-gray-600 dark:text-gray-400">
        Unable to load this invoice right now.
      </p>
      <p className="flex items-center gap-2 flex-wrap">
        <Link
          to="/dashboard/invoices"
          className="rounded-sm bg-cyan-600 px-2 py-1 text-sm font-black uppercase text-white"
        >
          Back to invoices
        </Link>
      </p>
      <ErrorComponent error={error} />
    </div>
  );
}

function InvoiceDetailPage() {
  const { id } = Route.useParams();
  const asOf = Route.useLoaderData();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const options = invoiceQueryOptions(id);
  const query = useSuspenseQuery(options);

  return (
    <InvoiceManager
      key={id}
      asOf={asOf}
      data={query.data.data}
      onDeleted={() => {
        queryClient.setQueryData(
          invoicesQueryOptions.queryKey,
          (current) =>
            current && {
              data: current.data.filter((invoice) => invoice.id !== id),
            },
        );
        queryClient.removeQueries({ queryKey: options.queryKey, exact: true });
        void navigate({ to: "/dashboard/invoices" });
      }}
      onSaved={(invoice) => {
        queryClient.setQueryData(options.queryKey, { data: invoice });
        queryClient.setQueryData(
          invoicesQueryOptions.queryKey,
          (current) =>
            current && {
              data: current.data.map((item) =>
                item.id === id ? invoice : item,
              ),
            },
        );
        void query.refetch();
      }}
    />
  );
}
