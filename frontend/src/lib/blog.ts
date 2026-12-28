import { parse } from "yaml";
import { z } from "zod";

const frontmatter = z.object({
  title: z.string().trim().min(1),
  description: z.string().trim().min(1),
  date: z.iso.date(),
  category: z.string().trim().min(1),
});

const markdownFiles = import.meta.glob<string>("../content/blog/*.md", {
  eager: true,
  import: "default",
  query: "?raw",
});

export const posts = Object.entries(markdownFiles)
  .map(([path, source]) => {
    const slug = path.split("/").pop()!.slice(0, -3);
    const match = /^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(source);

    if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug) || !match) {
      throw new Error(
        `Invalid blog filename or missing frontmatter in ${path}`
      );
    }

    const metadata = frontmatter.safeParse(parse(match[1]));

    if (!metadata.success) {
      throw new Error(
        `Invalid blog frontmatter in ${path}: ${metadata.error.message}`
      );
    }

    return {
      ...metadata.data,
      slug,
      body: source.slice(match[0].length).trim(),
    };
  })
  .sort((a, b) => b.date.localeCompare(a.date) || a.slug.localeCompare(b.slug));

const dateFormat = new Intl.DateTimeFormat("en", {
  dateStyle: "medium",
  timeZone: "UTC",
});

export function formatPostDate(date: string) {
  return dateFormat.format(new Date(date));
}
