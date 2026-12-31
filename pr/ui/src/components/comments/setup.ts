export const steps = {
  extension: [
    ['Download', 'Download and extract Gavel', 'Extract the ZIP to a folder you can keep. Chrome loads the extension directly from this folder.'],
    ['Extensions', 'Open Chrome extensions', 'Copy the address below, paste it into a new Chrome tab and press Enter.'],
    ['Developer', 'Enable Developer mode', 'Turn on Developer mode in the top right corner of the Extensions page.'],
    ['Unpacked', 'Load the extension', 'Click Load unpacked and choose the extracted folder containing manifest.json. Pin Gavel from the Extensions menu.'],
    ['Project', 'Connect your website', 'Open the website and click Gavel in the Chrome toolbar. In Settings, check the dashboard address below. Choose your project and enable Gavel for this site.'],
    ['Comment', 'Leave a comment', 'Select an element, choose Comment, enter your feedback and check the destination before posting.'],
  ],
  bookmarklet: [
    ['Bookmarks', 'Show the bookmarks bar', 'From the browser menu, open Bookmarks and enable Show bookmarks bar. In Chrome press Ctrl+Shift+B or ⌘+Shift+B on Mac.'],
    ['Drag', 'Save the bookmarklet', 'Drag the button below to your bookmarks bar. You can also copy the bookmarklet and paste it into the URL field of a new bookmark.'],
    ['Navigate', 'Open your website', 'Go to the page you want to review. Keep Gavel running so the bookmarklet can connect.'],
    ['Activate', 'Open Gavel on the page', 'Click Comment with Gavel in the bookmarks bar and choose a project. Repeat after a full page load. If the site blocks scripts or frames, use the extension.'],
    ['Comment', 'Leave a comment', 'Click Pick element, select the item and post your comment. The page URL and selected element are shared with your Gavel project.'],
  ],
} as const;

export function setupRoute(url: URL): { method: keyof typeof steps | null; step: number; target: string } {
  const method = url.searchParams.get('method');
  const step = Number(url.searchParams.get('step') ?? 1);
  if (method !== null && method !== 'extension' && method !== 'bookmarklet') throw new Error('Unknown setup method');
  if (!Number.isInteger(step) || step < 1 || step > (method ? steps[method].length : 1)) throw new Error('Unknown setup step');
  let target = '';
  if (url.hash) {
    const site = new URL(url.hash.slice(1));
    if (!['http:', 'https:'].includes(site.protocol) || site.username || site.password) throw new Error('Use an HTTP or HTTPS address without credentials.');
    target = site.href;
  }
  return { method, step, target };
}

export function bookmarklet(origin: string) {
  const src = new URL('/_assets/review/bookmarklet.js', origin);
  return `javascript:void(function(){var s=document.createElement("script");s.src=${JSON.stringify(src.href)};s.onerror=function(){alert("Check that Gavel is running and this site permits scripts, or install the Gavel extension.")};document.head.appendChild(s)}())`;
}
