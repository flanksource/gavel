# Gavel Chrome extension privacy policy

Draft for review · Flanksource · Extension version 0.3.0 · Last updated December 21, 2026

Gavel lets you comment on webpages, create tasks (TODOs) and send work to AI agents. **Gavel can send page details and some unsent drafts to your configured dashboard before you post.** On sites Chrome lets Gavel access, page scripts can request and receive an uncropped image of the visible tab even if you did not enable Gavel yourself or take a screenshot.

## Where your data goes

Flanksource publishes the extension. The dashboard you connect to receives your feedback and handles project storage and agent runs. Check the dashboard address in the popup. Each site can have its own destination.

- **Local or self-hosted:** The default dashboard runs on your computer at `http://localhost:9092`. If you or your organization host Gavel, you control that dashboard's storage, access and integrations. External services described below can still receive data.
- **Flanksource-hosted:** Flanksource operates the dashboard and receives the data sent to it. See [Flanksource's privacy policy](https://www.flanksource.com/privacy) for information about its services and privacy requests.

Gavel requires HTTPS for remote dashboards. It accepts unencrypted HTTP only for `localhost`, `127.0.0.1` and `[::1]` on your computer.

## When you visit a site

Opening Gavel from the toolbar gives it temporary access to the current tab. When you switch Gavel on, it requests ongoing access to that site so it can run on future visits. **Allow access** requests access to your dashboard if Chrome hasn't already granted it. Chrome remembers grants until you revoke them. Switching Gavel off does not revoke access.

On sites where you have enabled Gavel, it sets up communication with the page and checks its saved settings on each load. The picker can start automatically and install a React developer tools hook to identify components. Local file access covers all local files you open in Chrome. If you grant it, page addresses sent to the dashboard can include local paths and usernames.

**The site's on/off switch is not an access restriction.** Scripts on the page can read and change site settings, including the enabled state, dashboard address, project, model and session identifiers. They can also trigger activation. To restrict which sites Gavel can access, use Chrome's extension site access controls.

## Before you post

Opening the toolbar popup reads the current tab's address and title. When Chrome permits dashboard access, the popup requests projects and available models, even if Gavel is off for that site. It also requests agent sessions when a project is selected. When Gavel starts on a site, it loads projects and their labels for offline use. The task form loads existing tasks for the selected project and, for new tasks, the available agent run options.

**Even when minimized**, the panel looks up comments, recipients and delivery settings as you navigate. The page identifier omits the query string but includes the path and the fragment after `#`, which can contain sensitive information. Delivery previews include the page title. The panel listens for live updates and, when agent sessions are available, checks for session changes about every five seconds while the tab is visible.

**Draft previews:** To show who will receive a comment, the delivery preview sends the entire nonempty draft to the dashboard if you select a mention, choose a specific session or type any `@` character, including one in an email address. The preview waits 250 milliseconds after an edit. Pausing again after further edits can send another copy. Discarding the draft does not retract earlier previews.

## What you capture

The picker processes pointer movements and keyboard shortcuts locally to identify elements. Selecting an element can add its text, HTML, attributes, CSS selectors, React component stack, source paths and line numbers to a draft. Opening the task form prepares this information in the browser. Posting a comment or saving a task can send it with the full page address, including query string and fragment, screenshots and images you paste or choose from disk.

**Screenshots:** Chrome requires temporary tab access to capture the visible part of the current tab. The extension passes that image to the webpage, where the picker crops it to the selection for the attachment. While Gavel is active and has temporary tab access, page scripts can request and receive the uncropped image without you taking a screenshot. Scripts can also request image uploads to the dashboard while Gavel is active.

**Clipboard:** The screenshot copy actions upload the cropped image to your dashboard immediately and copy a link or Markdown containing the link to your clipboard. The upload can remain on the dashboard even if the clipboard write fails or you never save a task.

## Who receives information

- Your dashboard operator and people with access to the project or session may see feedback, attachments, author and assignee details, replies, task details and pull request links.
- Depending on your settings, Gavel can automatically route comments to an existing or new agent session. You can also request an agent run for a task. The agent, its tools and its configured model provider may process comments, replies, edits, task descriptions, page and code context, attachment links and files they retrieve. Gavel displays session updates and transcripts in the panel.
- The picker can ask the current site for source information. When you open a source file, the picker first tries the site's editor integration. If that fails, it can send the full local file path and line number to `react-grab.com`, a third-party site. The path can reveal your username and directory structure.
- The bundled picker requests the Geist font through Google Fonts. Whether the browser contacts Google depends on its cache and the site's loading rules.

Network recipients can see your IP address and browser information. Requests from a webpage can also identify the referring site. Gavel's dashboard API client uses the browser's default same-origin credentials setting. Opening dashboard links or loading attachment images can send cookies according to browser and cookie settings.

## Storage and deletion

Gavel stores preferences and tab state in Chrome without using Chrome Sync. The panel saves drafts by page in session storage for recovery. Site-specific settings live in the website's own local storage and can remain readable by the site after you remove the extension.

Gavel stores queued work and cached data in a local browser database (IndexedDB). It checks for pending deliveries at startup and about once a minute, even after you close the tab. Disabling a site or switching dashboards does not cancel queued work or change its destination.

- Pending or failed deliveries can retain the full submission, screenshots, attachments and error details without a fixed expiry. Some failures require a manual retry.
- After comment delivery, a receipt replaces the draft. It includes the dashboard, project, page identifier, comment IDs and delivery time. A later sync removes receipts older than 24 hours.
- After a successful task save, Gavel clears queued attachments but keeps the task record. This includes the full description and captured markup, source URL, workspace path, labels, pull request link, run settings and any run result or session ID. These records and cached project lists, task summaries and recent workspace choices have no fixed expiry.

The extension has no control to cancel individual queued items or clear the entire cache. Removing the extension clears extension storage, including unsent work. Clear the website's data separately to remove site settings, and clear your clipboard if needed. These actions do not erase copies already sent.

Deleted dashboard comments may remain recoverable. Gavel archives tasks with their history. Standalone uploads, agent transcripts, logs and backups may have separate retention periods. For access, correction or deletion, contact your dashboard operator. For Flanksource-hosted dashboards or questions about this extension, email [privacy@flanksource.com](mailto:privacy@flanksource.com).

## Limited Use

**Proposed commitment for publisher review:** Flanksource will use and transfer data obtained through the extension in accordance with the [Chrome Web Store User Data Policy](https://developer.chrome.com/docs/webstore/program-policies/limited-use), including its Limited Use requirements.
