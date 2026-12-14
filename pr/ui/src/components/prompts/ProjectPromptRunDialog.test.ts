import { describe, expect, it } from 'vitest';
import type { PromptCatalogEntry } from '@flanksource/clicky-ui/ai';
import { promptSchemaDefaults, promptVariableDefaults } from './ProjectPromptRunDialog';
import { runnablePromptOptions } from './promptCatalog';

describe('runnablePromptOptions', () => {
  it('offers the library prompts by the bare name Captain runs, leaving configured prompts out', () => {
    const entries = [
      { id: 'library.ship', title: 'Ship the branch' },
      { id: 'library.branch-rebase', title: 'branch-rebase' },
      { id: 'todos.verify', title: 'Acceptance checklist' },
    ] as PromptCatalogEntry[];

    expect(runnablePromptOptions(entries)).toEqual([
      { value: 'ship', label: 'ship — Ship the branch' },
      { value: 'branch-rebase', label: 'branch-rebase' },
    ]);
  });
});

const launch = { project: 'acme', workDir: '/work/acme', path: 'src/app.ts' };

describe('promptVariableDefaults', () => {
  it('prefills only declared PR inputs and keeps the checkout as repo', () => {
    const defaults = { number: '7', url: 'https://github.com/acme/widget/pull/7', branch: 'feature', base: 'main', head: 'abc123' };
    expect(promptVariableDefaults({ ...launch, defaults, variables: ['repo', 'number', 'branch', 'head'] })).toEqual({
      repo: launch.workDir, number: '7', branch: 'feature', head: 'abc123',
    });
    expect(promptSchemaDefaults({ ...launch, defaults, schema: { type: 'object', properties: {
      url: { type: 'string' }, base: { type: 'string' }, mode: { type: 'string', default: 'review' },
    } } })).toEqual({ url: defaults.url, base: 'main', mode: 'review' });
  });

  it('prefills path, directory and project variables and leaves the rest blank', () => {
    expect(promptVariableDefaults({ ...launch, variables: ['file', 'worktree', 'project', 'question'] })).toEqual({
      file: 'src/app.ts',
      worktree: '/work/acme',
      project: 'acme',
      question: '',
    });
  });

  it('leaves a path variable blank for a project-level run', () => {
    expect(promptVariableDefaults({ ...launch, path: '', variables: ['path'] })).toEqual({ path: '' });
  });
});
