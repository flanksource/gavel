# Gavel Chrome extension privacy policy

Draft for review · Version 0.3.0 · December 20, 2026

Gavel lets you comment on webpages, create tasks (TODOs) and send work to AI agents. **Gavel can send page details and some unsent drafts to your configured dashboard before you post.** When you take a screenshot, scripts on the page can access the full visible tab image before Gavel crops it.

## When you visit a site

Gavel requests access to all websites. On each page Chrome permits it to access, Gavel checks the site's saved settings and sets up communication between the page and the extension. If Gavel is enabled for that site, the picker and panel start automatically. Local files are also in scope if you allow file access in Chrome.

Opening the popup reads the current tab's address and title. Gavel can contact your dashboard to load projects, models and sessions. The default dashboard runs on your computer at `http://localhost:9092`. Each site can have a different dashboard. Scripts on the site can read and change its saved settings, including the dashboard address. Check the destination before sharing information. Use HTTPS for remote dashboards because HTTP leaves traffic unencrypted.

## Before you post

The active panel looks up comments, recipients and delivery settings as you navigate. For these lookups, Gavel sends the page address without the query string but keeps the path and the fragment after `#`. Delivery previews can also include the page title.

To show where a comment will go, Gavel can send **the entire draft** to the dashboard when the text contains `@`, you select a mention or you choose a specific session. Discarding the draft does not retract a preview already sent.

## What you capture

The picker uses pointer movements, selections and keyboard shortcuts to identify elements. Comments and tasks can include the full page address, title, text, HTML, attributes, element identifiers, component names, source file paths, line numbers, screenshots and pasted images. Addresses and markup can contain sensitive information that isn't visible on screen.

**Screenshots:** Chrome captures the visible part of the current tab. The extension passes that image to the webpage, where the picker crops it to the selection. Scripts running on the page can request and receive the uncropped image while Gavel is active. The picker uses the cropped image for the attachment. Only enable Gavel on sites you trust.

**Clipboard:** Gavel can copy text or images to your clipboard. Copying a screenshot link or Markdown containing that link uploads the cropped image to your dashboard immediately, even if you never save a task.

## Who receives information

- Your dashboard operator and people with access to the project or session may see feedback, attachments, author and assignee details, replies, task details and pull request links.
- Depending on your settings, Gavel can automatically route comments to an existing or new agent session. You can also request an agent run for a task. The agent, its tools and its configured model provider may process messages, page and code context, and attachment links. Gavel displays session updates and transcripts in the panel.
- The picker may contact the site's development server to locate source code or open a file. If the editor request fails, Gavel may open `react-grab.com` with the source file path and line number. The picker may load fonts from Google Fonts.

Network requests can reveal your IP address, browser details and, depending on browser policy, the referring site. Opening a dashboard link can use that site's sign-in cookies. The extension's own dashboard API requests do not explicitly include cross-origin sign-in cookies.

## Storage and deletion

Chrome stores extension preferences, temporary tab state, drafts, cached project and task information, and queued work. Gavel retries pending deliveries in the background, even after you close the tab. Disabling Gavel on a site or switching dashboards does not cancel queued work.

After delivering a comment, Gavel replaces the queued draft with a receipt. A later sync removes receipts older than 24 hours. After saving a task, Gavel clears the queued attachments but keeps the task text and source address. Cached data, saved task records and undelivered work have no fixed expiry in this version.

To limit future access, disable Gavel in the popup and restrict site access in Chrome. Removing the extension clears its local storage, including unsent work. Clear site data separately to remove site settings, and clear your clipboard if needed. These actions do not erase copies already sent.

For access, corrections or deletion, contact the operator of the dashboard you used. Deleted comments may remain recoverable, and Gavel archives tasks with their history. Attachments, agent transcripts, logs and backups may have separate retention periods.
