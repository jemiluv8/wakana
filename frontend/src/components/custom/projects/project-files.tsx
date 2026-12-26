import truncate from "lodash/truncate";
import { LucideCopy } from "lucide-react";
import { toast } from "sonner";

import type { SummariesResponse } from "~/types";

export interface iProps {
  data: SummariesResponse[];
  field: "branches" | "entities";
  title: string;
  showCopy?: boolean;
}

const formatFileName = (fileName: string) => {
  const arr = Array.from(fileName);
  const reversed = truncate(arr.reverse().join(""), { length: 30 });
  return Array.from(reversed).reverse().join("");
};

function TableRow({
  name,
  text,
  showCopy,
}: {
  name: string;
  text: string;
  showCopy: boolean;
}) {
  const copyApiKeyToClickBoard = async (key: string) => {
    try {
      await navigator.clipboard.writeText(key);
      toast.success("Copied!", {
        description: "Copied!",
      });
    } catch (error) {
      toast.error("Copy to clipboard failed", {
        description:
          (error as Error).message ||
          "You're likely using an old browser that doesn't support this feature.",
      });
    }
  };
  return (
    <tr key={name} title={name}>
      <td className="text-left text-sm">{text}</td>
      <td className="text-right text-xs">{formatFileName(name)}</td>
      {showCopy && (
        <td
          className="w-1 text-right text-xs"
          onClick={() => copyApiKeyToClickBoard(name)}
        >
          <LucideCopy className="hover-view cursor-pointer" size={10} />
        </td>
      )}
    </tr>
  );
}

export function ProjectFiles({ data, title, field, showCopy = false }: iProps) {
  const seen = new Set<string>();
  const entities = data
    .flatMap((day) => day[field] ?? [])
    .filter((entity) => {
      if (seen.has(entity.name)) return false;
      seen.add(entity.name);
      return true;
    });

  return (
    <div>
      <h1 className="text-center">{title}</h1>
      {entities.length > 0 ? (
        <table className="entities-table">
          <tbody>
            {entities.map((entity) => (
              <TableRow
                key={entity.name}
                name={entity.name}
                text={entity.text}
                showCopy={showCopy}
              />
            ))}
          </tbody>
        </table>
      ) : (
        <p className="text-sm text-muted-foreground">
          {field === "entities" ? "No file activity." : "No branch activity."}
        </p>
      )}
    </div>
  );
}
