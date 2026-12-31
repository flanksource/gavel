import { useEffect, useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { bookmarklet, setupRoute, steps } from './setup';

type Method = keyof typeof steps;
const base = import.meta.env.DEV ? '/review/' : '/_assets/review/';
const link = 'inline-flex items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground';

function Illustration({ scene, label }: { scene: string; label: string }) {
  const [playing, play] = useState(() => !window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  const [visible, show] = useState(false);
  const [node, setNode] = useState<HTMLDivElement | null>(null);
  useEffect(() => {
    if (!node) return;
    const observer = new IntersectionObserver(entries => show(entries.some(entry => entry.isIntersecting)));
    observer.observe(node);
    return () => observer.disconnect();
  }, [node]);
  return <div ref={setNode} className="relative">
    <img className="aspect-video w-full rounded-lg" alt={label} src={base + scene + (playing && visible ? '.webp' : '-still.webp')} />
    <Button size="sm" variant="outline" className="absolute right-2 bottom-2 bg-background" onClick={() => play(!playing)}>{playing ? 'Stop' : 'Replay'}</Button>
  </div>;
}

function Actions({ scene }: { scene: string }) {
  const [feedback, setFeedback] = useState('');
  const value = scene === 'Drag' ? bookmarklet(location.origin) : scene === 'Extensions' ? 'chrome://extensions' : location.origin;
  if (scene === 'Download') return <a className={link} download href={base + 'gavel-extension.zip'}>Download extension ZIP</a>;
  if (!['Drag', 'Extensions', 'Project'].includes(scene)) return null;
  return <div className="flex flex-wrap items-center gap-3">
    {scene === 'Drag' ? <a className={link + ' cursor-grab'} draggable ref={node => { node?.setAttribute('href', value); }} onClick={event => event.preventDefault()}>Comment with Gavel</a>
      : <code className="break-all">{value}</code>}
    <Button variant="outline" onClick={async () => {
      try { await navigator.clipboard.writeText(value); setFeedback('Copied'); }
      catch (err) { setFeedback(String(err)); }
    }}>{scene === 'Drag' ? 'Copy bookmarklet' : 'Copy address'}</Button>
    <span role="status" className="text-sm">{feedback}</span>
  </div>;
}

function Guide({ method, step, target }: ReturnType<typeof setupRoute>) {
  function go(next: Method | null, index = 1) {
    const url = new URL(location.href);
    url.search = next ? new URLSearchParams({ method: next, step: String(index) }).toString() : '';
    history.pushState(null, '', url);
    window.dispatchEvent(new PopStateEvent('popstate'));
  }
  if (!method) return <div className="grid gap-5 sm:grid-cols-2">
    {(['extension', 'bookmarklet'] as const).map(option => <article key={option} className="flex flex-col gap-4 rounded-xl border border-border bg-card p-4">
      <Illustration scene={option === 'extension' ? 'Project' : 'Drag'} label={option === 'extension' ? 'Enable Gavel on a site' : 'Save Gavel to the bookmarks bar'} />
      <h2 className="text-lg font-semibold">{option === 'extension' ? 'Chrome extension' : 'Bookmarklet'}</h2>
      <p className="flex-1 text-sm text-muted-foreground">{option === 'extension' ? 'Recommended for regular reviews. Enable once per site, capture screenshots and queue comments offline.' : 'For occasional feedback. Save a bookmark and click it whenever you want to comment on an open page.'}</p>
      <Button onClick={() => go(option)}>{option === 'extension' ? 'Install extension' : 'Set up bookmarklet'}</Button>
    </article>)}
  </div>;
  const list = steps[method];
  const [scene, title, description] = list[step - 1]!;
  return <section key={scene} className="mx-auto flex max-w-2xl flex-col items-start gap-4 rounded-xl border border-border bg-card p-5">
    <p className="text-sm text-muted-foreground">{method === 'extension' ? 'Chrome extension' : 'Bookmarklet'} · Step {step} of {list.length}</p>
    <h2 className="text-xl font-semibold">{title}</h2>
    <Illustration scene={scene} label={title}/>
    <p className="text-sm leading-relaxed">{description}</p>
    <Actions scene={scene}/>
    <div className="flex w-full justify-between border-t border-border pt-4">
      <Button variant="outline" onClick={() => step === 1 ? go(null) : go(method, step - 1)}>Back</Button>
      {step < list.length ? <Button onClick={() => go(method, step + 1)}>Next</Button> :
        <a className={link} rel="noreferrer" href={target || '/comments'}>{target ? 'Done · Open website' : 'Done'}</a>}
    </div>
  </section>;
}

export function WebsiteSetup() {
  const [href, setHref] = useState(location.href);
  useEffect(() => {
    const update = () => setHref(location.href);
    window.addEventListener('popstate', update);
    return () => window.removeEventListener('popstate', update);
  }, []);
  let route;
  try { route = setupRoute(new URL(href)); }
  catch (error) { return <main className="p-6"><p role="alert">{String(error)}</p><a href="/comments/setup">Restart setup</a></main>; }
  return <main className="h-screen overflow-auto bg-background text-foreground">
    <div className="mx-auto max-w-4xl space-y-5 px-4 py-8">
      <a className="text-sm text-muted-foreground" href="/comments">← Comments</a>
      <h1 className="text-2xl font-semibold">Comment on a website</h1>
      {route.target && <p className="break-all text-sm">Reviewing <a className="underline" href={route.target} target="_blank" rel="noreferrer">{route.target}</a></p>}
      <Guide {...route}/>
    </div>
  </main>;
}
