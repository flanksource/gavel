import {bundle} from '@remotion/bundler';
import {getCompositions, renderFrames} from '@remotion/renderer';
import {mkdir, mkdtemp, readdir, rm} from 'node:fs/promises';
import {execFileSync} from 'node:child_process';
import {resolve} from 'node:path';

const output = resolve('../../pr/ui/public/review');
const temp = resolve('../../.tmp/remotion');
await mkdir(temp, {recursive: true});
await mkdir(output, {recursive: true});
// Each composition renders over a thousand frames, so what is temporary is
// removed as soon as it is used, and when a step fails.
const within = async (prefix, work) => {
  const dir = await mkdtemp(temp + '/' + prefix);
  try {
    return await work(dir);
  } finally {
    await rm(dir, {recursive: true, force: true});
  }
};
await within('bundle-', async outDir => {
  const serveUrl = await bundle({entryPoint: resolve('index.tsx'), outDir});
  for (const composition of await getCompositions(serveUrl)) {
    await within(composition.id, async outputDir => {
      await renderFrames({serveUrl, composition, outputDir, imageFormat:'png',
        onFrameUpdate: () => {}, onStart: () => {}});
      const frames = (await readdir(outputDir)).filter(name => name.endsWith('.png'))
        .sort((a,b) => a.localeCompare(b, 'en', {numeric:true})).map(name => resolve(outputDir,name));
      if (frames.length !== composition.durationInFrames) throw new Error('Missing frames for '+composition.id);
      const path = resolve(output, composition.id);
      execFileSync('img2webp', ['-loop','0','-lossless','-d',String(1000 / composition.fps),...frames,'-o',path+'.webp']);
      execFileSync('cwebp', ['-quiet','-lossless',frames[80],'-o',path+'-still.webp']);
    });
  }
});
