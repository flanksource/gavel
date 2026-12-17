import { describe, expect, it } from 'vitest';
import type { PromptCatalogEntry } from '@flanksource/clicky-ui/ai';
import { promptVariableDefaults } from './ProjectPromptRunDialog';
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
  it('prefills path, repo and project variables and leaves worktree and the rest blank', () => {
    expect(promptVariableDefaults({ ...launch, variables: ['file', 'repo', 'worktree', 'project', 'question'] })).toEqual({
      file: 'src/app.ts',
      repo: '/work/acme',
      worktree: '',
      project: 'acme',
      question: '',
    });
  });

  it('leaves a path variable blank for a project-level run', () => {
    expect(promptVariableDefaults({ ...launch, path: '', variables: ['path'] })).toEqual({ path: '' });
  });
});
