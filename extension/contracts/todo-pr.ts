/** Shared by the dashboard and offline captures. Matches todos/types.PRFromURL. */
export function todoPRLink(value: string): { number: number; url: string } | undefined {
  if (!value.trim()) return undefined;
  const url = new URL(value.trim());
  const path = decodeURIComponent(url.pathname).replace(/\/$/, "");
  const number = Number(path.split("/").at(-1));
  const github = url.host === "github.com" && /^\/[^/]+\/[^/]+\/pull\/\d+$/.test(path);
  const azure = (url.host === "dev.azure.com" && /^\/[^/]+(?:\/[^/]+)?\/_git\/[^/]+\/pullrequest\/\d+$/.test(path))
    || (/^[^.]+\.visualstudio\.com$/.test(url.host) && /^(?:\/[^/]+)?\/_git\/[^/]+\/pullrequest\/\d+$/.test(path.replace(/^\/DefaultCollection\//i, "/")));
  if ((!github && !azure) || url.protocol !== "https:" || url.username || url.password || url.search || url.hash || !Number.isSafeInteger(number) || number <= 0 || (azure && path.includes("\\")))
    throw new Error("Enter a GitHub or Azure DevOps HTTPS pull request URL without credentials, query or fragment");
  return { number, url: url.href.replace(/\/$/, "") };
}
