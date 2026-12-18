import {bundle} from '@remotion/bundler';
import {getCompositions, renderFrames} from '@remotion/renderer';
import {mkdir, mkdtemp, readdir} from 'node:fs/promises';
import {execFileSync} from 'node:child_process';
import {resolve} from 'node:path';

const output = resolve('../../pr/ui/public/review');
const temp = resolve('../../.tmp/remotion');
await mkdir(temp, {recursive: true});
await mkdir(output, {recursive: true});
const serveUrl = await bundle({entryPoint: resolve('index.tsx'), outDir: await mkdtemp(temp + '/bundle-')});
for (const composition of await getCompositions(serveUrl)) {
  const outputDir = await mkdtemp(temp + '/' + composition.id);
  await renderFrames({serveUrl, composition, outputDir, imageFormat:'png',
    onFrameUpdate: () => {}, onStart: () => {}});
  const frames = (await readdir(outputDir)).filter(name => name.endsWith('.png'))
    .sort((a,b) => a.localeCompare(b, 'en', {numeric:true})).map(name => resolve(outputDir,name));
  if (frames.length !== composition.durationInFrames) throw new Error('Missing frames for '+composition.id);
  const path = resolve(output, composition.id);
  execFileSync('img2webp', ['-loop','0','-lossless','-d',String(1000 / composition.fps),...frames,'-o',path+'.webp']);
  execFileSync('cwebp', ['-quiet','-lossless',frames[80],'-o',path+'-still.webp']);
}
