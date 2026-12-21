import { ENABLED_EVENT } from "./messages";

// Runs in the page's own world at document_start on approved sites, before any page
// script: react-dom only registers with a DevTools hook that already exists.
// The worker registers this script only while enabled. Waiting for async
// extension storage here would miss the first React render.

/** bippy's `install-hook-only` script, inlined by the extension build (the same script the playground shell runs first). */
declare const __INSTALL_REACT_DEVTOOLS_HOOK__: () => void;

if (!("__REACT_DEVTOOLS_GLOBAL_HOOK__" in window)) __INSTALL_REACT_DEVTOOLS_HOOK__();

const signal = () => window.dispatchEvent(new CustomEvent(ENABLED_EVENT));
if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", signal, { once: true });
else signal();
