import { installBookmarklet } from "../host/host";

try {
  const script = document.currentScript;
  if (!(script instanceof HTMLScriptElement)) throw new Error("Missing Gavel script address");
  installBookmarklet({ web: true, server: new URL(script.src).origin });
} catch (error) {
  alert(`Gavel comments could not start. ${String(error)}`);
}
