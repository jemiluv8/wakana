import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";

import { changeOrganization } from "~/lib/organizations.functions";

export function useOrganizationAction() {
  const router = useRouter();
  const query = useQueryClient();
  const change = useServerFn(changeOrganization);
  return useMutation({
    mutationFn: change,
    onSuccess: async ({ error }, { data }) => {
      if (error) {
        toast.error(error);
        return;
      }
      toast.success(
        data.action === "create"
          ? "Organization created"
          : data.action === "invite"
            ? "Invitation sent"
            : data.action === "timezone"
              ? "Reporting time zone saved"
              : "Invitation resent"
      );
      await Promise.all([
        router.invalidate(),
        query.invalidateQueries({ queryKey: ["organizations"] }),
      ]);
    },
    onError: () => toast.error("Could not save changes. Please try again."),
  });
}
