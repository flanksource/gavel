import { listDocs } from "../lib/mdx";

// The site has no base path, so Rspress's withBase is the identity.
export function withBase(path: string) {
  return path;
}

export function usePages() {
  return { pages: listDocs().map((doc) => ({
    routePath: `/docs/${doc.slug}`,
    title: doc.frontmatter.title,
    frontmatter: doc.frontmatter,
  })) };
}
