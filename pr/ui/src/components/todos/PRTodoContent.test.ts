import { describe, expect, it } from 'vitest';
import type { PRDetail, PRItem } from '../../types';
import { readPRTodoDraft, savePRTodoDraft, type PRTodoDraft } from './prTodoDraft';
import {
  buildPRTodoBody,
  buildPRTodoCandidates,
  buildPRTodoVerification,
  isPRTodoCriterion,
  type PRTodoCandidate,
} from './PRTodoContent';

const pr: PRItem = {
  number: 17,
  title: 'Keep PR failure context',
  author: 'octocat',
  repo: 'acme/widget',
  source: 'failure-details',
  target: 'main',
  state: 'OPEN',
  isDraft: false,
  url: 'https://github.com/acme/widget/pull/17',
  updatedAt: '2026-07-26T12:00:00Z',
  checkStatus: {
    passed: 0,
    failed: 1,
    running: 0,
    pending: 0,
    failures: [{
      name: 'unit-tests',
      failedSteps: ['Run tests'],
      logTail: 'check log must stay out of the body',
    }],
  },
};

const detail: PRDetail = {
  gavelResults: [
    {
      stickyId: 'linux',
      artifactId: 101,
      artifactUrl: 'https://example.test/artifacts/101',
      testsPassed: 10,
      testsFailed: 2,
      testsSkipped: 0,
      testsTotal: 12,
      lintViolations: 1,
      lintLinters: 1,
      hasBench: false,
      failures: [
        {
          suite: ['storage'],
          name: 'saves Unicode café',
          file: 'pkg/store/save_test.go',
          line: 41,
          failed: true,
          message: 'expected record to persist',
          stderr: '\u001b[31mstderr: persistence failed\u001b[0m\nstdout: retry exhausted',
        },
        {
          suite: ['storage'],
          name: 'deselected linux failure',
          file: 'pkg/store/delete_test.go',
          line: 52,
          failed: true,
          message: 'must not be copied',
          stderr: 'deselected test log',
        },
      ],
      lint: [{
        linter: 'golangci-lint',
        success: false,
        duration: 0,
        violations: [{
          rule: { method: 'errcheck' },
          file: 'pkg/store/save.go',
          line: 23,
          message: 'return value is not checked',
        }],
      }],
    },
    {
      stickyId: 'macos',
      artifactId: 102,
      artifactUrl: 'https://example.test/artifacts/102',
      testsPassed: 8,
      testsFailed: 2,
      testsSkipped: 0,
      testsTotal: 10,
      lintViolations: 1,
      lintLinters: 1,
      hasBench: false,
      failures: [
        {
          suite: ['storage'],
          name: 'saves Unicode café',
          file: 'pkg/store/save_test.go',
          line: 41,
          failed: true,
          message: 'macOS shard failed independently',
          stderr: 'distinct shard output',
        },
      ],
      lint: [{
        linter: 'staticcheck',
        success: false,
        duration: 0,
        violations: [{
          rule: { method: 'SA4006' },
          file: 'pkg/store/delete.go',
          line: 19,
          message: 'deselected lint violation',
        }],
      }],
    },
  ],
  comments: [{
    id: 901,
    body: '# Review summary\n\nPlease keep the **public API** stable.\n\n## Verification\n\n### More detail\n\n```markdown\n## Acceptance Criteria\n```',
    author: 'reviewer',
    url: 'https://github.com/acme/widget/pull/17#discussion_r901',
    createdAt: '2026-07-26T12:30:00Z',
    path: 'pkg/store/save.go',
    line: 23,
  }],
};

describe('PRTodoContent', () => {
  it('builds stable candidates and retains repeated failures from distinct shards', () => {
    const candidates = buildPRTodoCandidates(pr, detail);

    expect(candidates.map(candidate => candidate.key)).toEqual([
      'test:0:0:saves Unicode café',
      'test:0:1:deselected linux failure',
      'test:1:0:saves Unicode café',
      'lint:0:golangci-lint:0:pkg/store/save.go:23:errcheck',
      'lint:1:staticcheck:0:pkg/store/delete.go:19:SA4006',
      'check:0:unit-tests',
      'comment:901:0',
    ]);
    expect(candidates.filter(candidate => candidate.primary === 'saves Unicode café')).toHaveLength(2);
  });

  it('copies every available selected test and lint detail into the body', () => {
    const candidates = buildPRTodoCandidates(pr, detail);
    const selectedKeys = new Set([
      'test:0:0:saves Unicode café',
      'test:1:0:saves Unicode café',
      'lint:0:golangci-lint:0:pkg/store/save.go:23:errcheck',
    ]);
    const body = buildPRTodoBody(pr, 'Keep the public API stable.', candidates.filter(candidate => selectedKeys.has(candidate.key)));

    expect(body).toContain('Keep the public API stable.');
    expect(body).toContain('_From [acme/widget#17](https://github.com/acme/widget/pull/17)._');
    expect(body).toContain('## Failure details');
    expect(body).toContain('### Failing tests');
    expect(body).toContain('### Lint violations');
    expect(body).toContain('storage › saves Unicode café');
    expect(body).toContain('pkg/store/save_test.go:41');
    expect(body).toContain('expected record to persist');
    expect(body).toContain('stderr: persistence failed');
    expect(body).toContain('stdout: retry exhausted');
    expect(body).toContain('macOS shard failed independently');
    expect(body).toContain('distinct shard output');
    expect(body).toContain('golangci-lint (errcheck)');
    expect(body).toContain('pkg/store/save.go:23');
    expect(body).toContain('return value is not checked');
    expect(body).not.toContain('\u001b[31m');
    expect(body).not.toContain('deselected linux failure');
    expect(body).not.toContain('deselected test log');
    expect(body).not.toContain('deselected lint violation');
  });

  it('copies selected comment markdown beneath its source heading and retains verification selectors', () => {
    const candidates = buildPRTodoCandidates(pr, detail);
    const selected = candidates.filter(candidate => candidate.group === 'checks' || candidate.group === 'comments');

    const body = buildPRTodoBody(pr, '', selected);
    expect(body).toContain('## Review comments\n\n### Review summary');
    expect(body).toContain('**Author:** @reviewer');
    expect(body).toContain('**Location:** ` pkg/store/save.go:23 `');
    expect(body).toContain('#### Review summary');
    expect(body).toContain('Please keep the **public API** stable.');
    expect(body).toContain('##### Verification');
    expect(body).toContain('###### More detail');
    expect(body).toContain('```markdown\n## Acceptance Criteria\n```');
    expect(body).toContain('[View comment on GitHub](https://github.com/acme/widget/pull/17#discussion_r901)');
    expect(body).not.toContain('check log must stay out of the body');
    expect(buildPRTodoVerification(pr, candidates, selected)).toEqual({
      prNumber: 17,
      repo: 'acme/widget',
      commentIds: [901],
      actions: ['*'],
    });
  });

  it('copies only selected comments and converts setext headings below the comment heading', () => {
    const comments: PRDetail = {
      comments: [
        { id: 11, body: 'Title\n=====\n\nDetail', author: 'one', url: 'https://example.test/11', createdAt: '2026-07-26T12:30:00Z' },
        { id: 12, body: 'Leave this out', author: 'two', url: 'https://example.test/12', createdAt: '2026-07-26T12:30:00Z' },
      ],
    };
    const selected = buildPRTodoCandidates(pr, comments).filter(candidate => candidate.commentId === 11);

    const body = buildPRTodoBody(pr, '', selected);
    expect(body).toContain('#### Title\n\nDetail');
    expect(body).not.toContain('Leave this out');
    expect(body).not.toContain('## Failure details');
  });

  it('omits failure details without selected tests or lint violations', () => {
    expect(buildPRTodoBody(pr, 'Notes only.', [])).toBe(
      'Notes only.\n\n_From [acme/widget#17](https://github.com/acme/widget/pull/17)._',
    );
  });

  it('quotes multiline Markdown-looking content with a longer fence', () => {
    const candidate: PRTodoCandidate = {
      key: 'test:markdown',
      group: 'tests',
      text: 'Test `Markdown output` passes',
      primary: 'Markdown output',
      detail: {
        heading: 'Markdown output',
        message: 'message line\n## Acceptance Criteria',
        log: 'before\n````\n## Verification\n````\nafter',
      },
    };
    const body = buildPRTodoBody(pr, '', [candidate]);

    expect(body).toContain('> ```');
    expect(body).toContain('> ## Acceptance Criteria');
    expect(body).toContain('> `````');
    expect(body).toContain('> ## Verification');
    expect(body.match(/^## Acceptance Criteria$/gm)).toBeNull();
    expect(body.match(/^## Verification$/gm)).toBeNull();
  });

  it('classifies only tests and lint as acceptance criteria', () => {
    const candidates = buildPRTodoCandidates(pr, detail);

    expect(candidates.filter(isPRTodoCriterion).map(candidate => candidate.group)).toEqual([
      'tests',
      'tests',
      'tests',
      'lint',
      'lint',
    ]);
  });

  describe('merge conflicts', () => {
    const conflicting: PRDetail = {
      ...detail,
      pr: {
        number: 17, title: pr.title, author: { login: 'octocat' }, headRefName: 'failure-details', baseRefName: 'release',
        state: 'OPEN', isDraft: false, reviewDecision: '', mergeable: 'CONFLICTING', url: pr.url, mergeStateStatus: 'DIRTY',
        mergeReadiness: { state: 'conflicting', reasons: ['conflicts with base'] },
      },
    };

    it('lists a conflicting PR\'s merge conflict first, as an acceptance criterion against its base', () => {
      const candidates = buildPRTodoCandidates(pr, conflicting);

      expect(candidates[0]).toMatchObject({
        key: 'conflict:release',
        group: 'conflicts',
        text: 'PR merges into `release` without conflicts',
        primary: 'Conflicts with release',
        secondary: 'conflicts with base',
      });
      expect(isPRTodoCriterion(candidates[0])).toBe(true);
      expect(candidates.filter(candidate => candidate.group === 'conflicts')).toHaveLength(1);
    });

    it.each([true, false])('restores a PR todo draft with the conflict selected=%s', selected => {
      const draft: PRTodoDraft = {
        dir: '/work/widget', title: 'Repair the branch', priority: 'medium', status: 'pending',
        notes: '', step: 'create', candidates: buildPRTodoCandidates(pr, conflicting),
        selectedKeys: selected ? ['conflict:release'] : [],
      };
      const restored = readPRTodoDraft(savePRTodoDraft(pr, draft)).draft;
      expect(restored.selectedKeys).toEqual(draft.selectedKeys);
      expect(restored.candidates[0]).toMatchObject({ key: 'conflict:release', group: 'conflicts' });
    });

    it('detects conflicts from the list item alone before PR detail loads', () => {
      expect(buildPRTodoCandidates({ ...pr, mergeable: 'CONFLICTING' }, null).map(candidate => candidate.key)).toEqual([
        'conflict:main',
        'check:0:unit-tests',
      ]);
    });

    it('adds no conflict for a PR that merges cleanly or whose mergeability is unknown', () => {
      for (const mergeable of ['MERGEABLE', 'UNKNOWN', undefined]) {
        expect(buildPRTodoCandidates({ ...pr, mergeable }, detail).some(candidate => candidate.group === 'conflicts')).toBe(false);
      }
    });

    it('asks the todo to rebase onto the base in its own body section, ahead of failure details', () => {
      const selected = buildPRTodoCandidates(pr, conflicting).filter(candidate => candidate.group === 'conflicts' || candidate.key === 'test:0:0:saves Unicode café');

      const body = buildPRTodoBody(pr, '', selected);

      expect(body).toContain('## Merge conflicts\n\n#### Conflicts with release');
      expect(body).toContain('Rebase the branch onto the current `release`');
      expect(body.indexOf('## Merge conflicts')).toBeLessThan(body.indexOf('## Failure details'));
      expect(body).toContain('### Failing tests');
      expect(body).not.toContain('### Lint violations');
      expect(buildPRTodoVerification(pr, buildPRTodoCandidates(pr, conflicting), selected)).toEqual({
        prNumber: 17, repo: 'acme/widget', conflicts: true,
      });
      expect(buildPRTodoVerification(pr, selected, selected.slice(1))).toBeUndefined();
    });
  });
});
