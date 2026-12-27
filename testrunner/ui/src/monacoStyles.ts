import styles from 'monaco-editor/min/vs/editor/editor.main.css?inline';

// Monaco's modules import their own CSS, which the library-mode build moves to a
// stylesheet the Go server does not serve. Without it the editor draws no line
// numbers and shows its hidden textarea, so the page brings the styles itself.
let installed = false;

export function installMonacoStyles() {
  if (installed) return;
  installed = true;
  const element = document.createElement('style');
  element.dataset.monaco = '';
  element.textContent = `${styles}\n.gavel-source-problem { color: var(--color-destructive, var(--destructive)) !important; font-style: italic; }`;
  document.head.appendChild(element);
}
