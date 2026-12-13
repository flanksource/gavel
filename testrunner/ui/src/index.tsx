import { lazy, Suspense } from 'react';
import { createRoot } from 'react-dom/client';
import { setFallbackIconProvider } from '@flanksource/clicky-ui/data';
import { clickyIconProvider } from '@flanksource/clicky-ui/icons';
import { FlanksourceIcon } from '@flanksource/clicky-ui/connections';
import styles from './index.css?inline';
import { App } from './App';

// Server-driven options carry icons as runtime names (a connection lookup's
// `postgres`, `opensearch`), which no import can resolve; without a provider
// clicky-ui draws them as `?` placeholders. clicky-ui's own set resolves its
// glyph names and FlanksourceIcon the product logos.
setFallbackIconProvider(clickyIconProvider(FlanksourceIcon));

// The bundle is inlined into the page by the Go server (and by hosts that embed
// it), so it brings its own stylesheet: clicky-ui's tokens and the utilities
// this package's components use, compiled by Tailwind at build time.
const stylesheet = document.createElement('style');
stylesheet.textContent = styles;
document.head.appendChild(stylesheet);

const TraceQuery = lazy(() => import('./TraceQuery'));
const mount = (window as Window & { __gavelQueryMount?: string }).__gavelQueryMount;
createRoot(document.getElementById('root')!).render(
  mount ? <Suspense fallback="Loading traces…"><TraceQuery mount={mount} /></Suspense> : <App />,
);
