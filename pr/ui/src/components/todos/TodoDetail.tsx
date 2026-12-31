import { useEffect, useRef, useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import './TodoDetail.css';
import { Markdown } from '@flanksource/clicky-ui/data';
import { UiArrowLeft, UiCheck, UiCopy, UiError, UiMarkdown } from '@flanksource/clicky-ui/icons';
import { ArchiveParentDialog } from './ArchiveParentDialog';
import { TodoChildren, TodoRouteLink } from './TodoChildren';
import type { TodoFamilyStatus } from './todoFamily';
import type { Project, TodoItem } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { EmptyPane } from '../DashboardLayout';
import { TodoTimeline } from './TodoTimeline';
import { TodoRunBranch } from './TodoRunBranch';
import { TodoRunLandActions } from './TodoRunLandActions';
import { TodoSession } from './TodoSession';
import { TodoPlan } from './TodoPlan';
import { statusClass, statusIcon, statusLabel } from './format';
import { TodoRunAdvancedDialog } from './TodoRunAdvancedDialog';
import { useReusableRunBranch } from './runBranchChoice';
import { defaultRunOptions, loadLastTodoRunOptions } from './run';
import { TodoPhaseButton, TodoPhaseTicks } from './TodoPhaseButton';
import { TodoRunStatusStrip } from './TodoRunStatusStrip';
import { TodoBodyEditor, TodoCommentBox, TodoTitleEditor } from './TodoCompose';
import { TodoVerification } from './TodoVerification';
import { TodoDetailTabs } from './TodoDetailTabs';
import { TodoSandboxRuns } from './TodoSandboxRuns';
import { TodoReviewBanner } from './planActions';
import { TodoNavigationControls, type TodoNavigationControlsProps } from './TodoNavigationControls';
import { TodoTagField } from './TodoTag';
import { TodoPRLink } from './TodoPRLink';
import { TodoPRStatus } from './TodoPRStatus';
import { TodoPRBadge } from './TodoPRBadge';
import { selectAttempt } from './TodoSessionDetail';
import { isCmuxMode } from './providers';
import { TodoLinks } from './TodoLinks';
import { useTodoDetail } from './useTodoDetail';
import { EditPencil, ExternalIssueLink, PriorityMenu, StatusMenu, TodoSection } from './TodoDetailFields';
import { VisibilityMenu } from './TodoVisibility';
import { currentAuthMode } from '../../query';
import { hostControlsVisible, sandboxRunsVisible, todoVisibilityVisible } from '../../hostedUI';
import { HeaderActionsMenu } from './TodoDetailActions';
import { todoRunPresetNames } from './runtimePresets';
import type { TodoDetailView } from '../../routes';
import { useIsMobile } from '../../useIsMobile';

const noTodos: TodoItem[] = [];
const readyFamily: TodoFamilyStatus = { state: 'ready' };

export interface TodoDetailProps {
  todo: TodoItem | null;
  loading: boolean;
  loadError?: string;
  dir: string;
  onChanged: (todo: TodoItem) => void;
  onDeleted: () => void;
  onBack?: () => void;
  workspaces?: Project[];
  onTransferred?: (toDir: string, todo: TodoItem) => void;
  navigation?: TodoNavigationControlsProps;
  // What the pane shows (detail tab, session inspector tab, selected attempts).
  // The dashboard routes it through the URL; the menubar keeps it local.
  view: TodoDetailView;
  onViewChange: (view: TodoDetailView, mode?: 'push' | 'replace') => void;
  // This todo's place in the hierarchy, read from its workspace's list (see
  // useTodoFamily). `childTodos` rather than `children`, which is React's.
  childTodos?: TodoItem[];
  parentTodo?: TodoItem | null;
  // Top-level todos of the workspace other than this one — the "Set parent…" choices.
  parentCandidates?: TodoItem[];
  // Whether the family above can be trusted: still loading or failed reads as
  // neither "no children" nor "no parent".
  familyStatus?: TodoFamilyStatus;
  // Opens another todo in place; without it a todo link is an ordinary page link.
  onOpenTodo?: (ref: string) => void;
}

export function TodoDetail(props: TodoDetailProps) {
  const { todo, loading, loadError, dir, onChanged, onBack, onTransferred, navigation, view, onViewChange, childTodos = noTodos, parentTodo = null, parentCandidates = noTodos, familyStatus = readyFamily, onOpenTodo } = props;
  const {
    advancedMode, setAdvancedMode, runSelections, setRunSelections, error, tab, setTab,
    editingTitle, setEditingTitle, editingBody, setEditingBody, draftTitle, setDraftTitle,
    draftBody, setDraftBody, copyState, runBusy, runError, runContext,
    busy, transferTargets, closed, body, events, verificationDetail, verificationError,
    verification, sessionAttemptCount, verificationRun, sessionStop, stoppableAttempt, fullTodoId, visibleLabels,
    tagIndex, tagCounts, viewSessionId, openRunId, viewingHistoricalSession, sessionInProgress,
    awaitingHumanAction, phaseOptions, runningPhaseLabel, changePhaseOptions, patch, comment,
    startEditTitle, startEditBody, saveTitle, saveBody, transferTo, pushToGithub,
    archived, archiveTodo, unarchiveTodo, archivePrompt, chooseArchiveChildren, cancelArchive,
    copyFullId, runPhase, stopRun, runTodo, submitAdvanced,
  } = useTodoDetail(props);
  const reusableBranch = useReusableRunBranch(dir, todo?.ref ?? '', events);
  const mobile = useIsMobile();
  const hosted = !hostControlsVisible(currentAuthMode());
  const [headerSlot, setHeaderSlot] = useState<HTMLElement | null>(null);
  const actionsSlot = mobile ? null : headerSlot;
  const [invalidStep, setInvalidStep] = useState(false);
  const canLeave = () => !invalidStep || window.confirm('Discard the step YAML that is not valid yet?');
  const shownRef = useRef(todo?.ref);
  useEffect(() => { shownRef.current = todo?.ref; }, [todo?.ref]);

  if (!todo) {
    return (
      <div className="flex h-full min-h-0 flex-col text-sm text-muted-foreground">
        {(onBack || navigation) && (
          <div className="flex shrink-0 items-center justify-between border-b border-border px-3 py-2">
            <div>
              {onBack && (
                <Button
                  variant="ghost"
                  size="icon"
                  type="button"
                  onClick={onBack}
                  title="Back to todos"
                  aria-label="Back to todos"
                  className="inline-flex h-8 w-8 items-center justify-center rounded-md hover:bg-muted hover:text-foreground"
                >
                  <UiArrowLeft className="text-base" />
                </Button>
              )}
            </div>
            {navigation && <TodoNavigationControls {...navigation} />}
          </div>
        )}
        <div className="flex min-h-0 flex-1 items-center justify-center px-4">
          {loading ? (
            <div className="flex items-center gap-2"><Spinner /> Loading todo</div>
          ) : loadError ? (
            <div role="alert" className="max-w-lg text-center text-destructive">
              <UiError className="mb-2 text-4xl" />
              <p>{loadError}</p>
            </div>
          ) : (
            <EmptyPane icon={UiCheck}>Select a todo</EmptyPane>
          )}
        </div>
      </div>
    );
  }

  const HeaderStatusIcon = statusIcon(todo.status);
  // The actions menu offers cmux Focus/Resume only for a session that ran in cmux.
  const viewedAttempt = selectAttempt(verificationDetail?.attempts ?? [], viewSessionId);
  const cmuxSession = isCmuxMode(viewedAttempt?.runtimeMode) && viewedAttempt?.providerSessionId
    ? { sessionId: viewedAttempt.providerSessionId, resumeDisabled: busy || runBusy || sessionInProgress || viewingHistoricalSession }
    : undefined;

  const sessionView = (
    <TodoSession
      dir={dir}
      sessionId={viewSessionId}
      active={tab === 'session'}
      todo={todo}
      onChanged={onChanged}
      onVerification={() => setTab('verification')}
      onRun={runTodo}
      onAdvanced={setAdvancedMode}
      runOptions={runSelections.run}
      planOptions={runSelections.plan}
      onRunOptionsChange={options => setRunSelections(previous => ({ ...previous, run: options }))}
      onPlanOptionsChange={options => setRunSelections(previous => ({ ...previous, plan: options }))}
      runBusy={runBusy}
      runDisabled={busy || runBusy || awaitingHumanAction}
      sessionTab={view.sessionTab}
      onSessionTabChange={sessionTab => onViewChange({ ...view, sessionTab })}
      openRunId={openRunId}
      onOpenRunChange={id => onViewChange({ ...view, tab: 'session', sessionIds: id ? [id] : [] })}
    />
  );
  // A run's page takes the whole pane: its own title and tabs replace the todo's.
  if (openRunId) return <div className="flex h-full flex-col bg-muted/30">{sessionView}</div>;
  // The one control that runs a step: the open tab's, else the one that comes
  // next. A verification saves the definition of done on screen first.
  const phaseButton = (save?: () => Promise<boolean>) => (
    <TodoPhaseButton
      todo={todo}
      sessionInProgress={sessionInProgress}
      tabStep={tab === 'verification' ? 'verify' : tab === 'plan' ? 'plan' : undefined}
      context={runContext}
      options={phaseOptions}
      disabled={busy || !runContext || verificationRun.isPending || invalidStep}
      busy={runBusy || verificationRun.isPending}
      onRunStep={async (name, extras) => {
        if (name === 'verify' && save && !await save()) return;
        await runPhase(name, { ...(phaseOptions[name] ?? loadLastTodoRunOptions(name, runContext)), ...extras });
      }}
      branchChoice={todo.pr ? undefined : reusableBranch}
      onReview={() => setTab(todo.status === 'review' ? 'plan' : 'overview')}
      onOptionsChange={changePhaseOptions}
      onAdvanced={async name => {
        if (name === 'verify' && save && !await save()) return;
        // Another todo may have been opened while this one saved.
        if (shownRef.current === todo.ref) setAdvancedMode(name);
      }}
    />
  );

  return (
    <div className="todo-detail flex h-full flex-col">
      <div className="todo-heading shrink-0 border-b border-border bg-background px-3 py-2 md:px-4 md:py-4">
        <div className="flex min-w-0 flex-col gap-2 md:gap-3">
          <div className="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-2">
            <div className="flex min-w-0 items-center gap-2">
              {onBack && (
                <Button
                  variant="ghost"
                  size="icon"
                  type="button"
                  onClick={() => { if (canLeave()) onBack(); }}
                  title="Back to todos"
                  aria-label="Back to todos"
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  <UiArrowLeft className="text-base" />
                </Button>
              )}
              {navigation && (!hosted || navigation.total > 1) && <TodoNavigationControls {...navigation}
                onPrevious={() => { if (canLeave()) navigation.onPrevious(); }}
                onNext={() => { if (canLeave()) navigation.onNext(); }} />}
              <div className="min-w-0 flex-1">
                {parentTodo ? (
                  <TodoRouteLink
                    todoRef={parentTodo.ref}
                    onOpen={onOpenTodo && (ref => { if (canLeave()) onOpenTodo(ref); })}
                    title={`Parent: ${parentTodo.title}`}
                    className="block max-w-full truncate text-xs text-muted-foreground hover:text-foreground hover:underline"
                  >
                    ↑ {parentTodo.title}
                  </TodoRouteLink>
                ) : todo.parentId && (
                  <span
                    className={`block text-xs ${familyStatus.state === 'error' ? 'text-red-600' : 'text-muted-foreground'}`}
                    title={familyStatus.state === 'error' ? familyStatus.message : undefined}
                  >
                    ↑ {familyStatus.state === 'loading' ? 'loading parent…' : familyStatus.state === 'error' ? 'parent unavailable' : 'parent not found'}
                  </span>
                )}
                {editingTitle ? (
                  <TodoTitleEditor
                    value={draftTitle}
                    busy={busy}
                    onChange={setDraftTitle}
                    onSave={saveTitle}
                    onCancel={() => setEditingTitle(false)}
                  />
                ) : (
                  <div className="group flex min-w-0 items-center gap-2">
                    {!hosted && <span
                      className={`inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full border md:hidden ${statusClass(todo.status)}`}
                      title={statusLabel(todo.status)}
                      aria-label={statusLabel(todo.status)}
                      role="img"
                    >
                      <HeaderStatusIcon className="text-xs" />
                    </span>}
                    <h1 className="min-w-0 flex-1 text-base font-semibold leading-6 text-foreground [overflow-wrap:anywhere] md:truncate md:text-xl md:leading-8">
                      {todo.title}
                    </h1>
                    {todo.pr && <TodoPRBadge pr={todo.pr} link />}
                    {!hosted && <span className="hidden md:flex">
                      <EditPencil label="Edit title" onClick={startEditTitle} disabled={busy} />
                    </span>}
                  </div>
                )}
              </div>
            </div>

            {/* Rendered only on mobile: as a third grid cell on desktop it took the
                title row's second column and pushed the run strip onto its own line. */}
            {mobile && <HeaderActionsMenu
              todo={todo}
              dir={dir}
              busy={busy}
              runBusy={runBusy}
              closed={closed}
              sessionInProgress={sessionInProgress}
              awaitingHumanAction={awaitingHumanAction}
              fullTodoId={fullTodoId}
              labels={visibleLabels}
              tags={tagIndex}
              transferTargets={transferTargets}
              canTransfer={!!onTransferred}
              parentCandidates={parentCandidates}
              hasChildren={childTodos.length > 0}
              onSetParent={parent => patch({ parent })}
              onRemoveParent={() => patch({ parent: '' })}
              onCopy={copyFullId}
              onEditTitle={startEditTitle}
              onStatus={status => patch({ status })}
              onPriority={priority => patch({ priority })}
              onTransfer={transferTo}
              onResume={() => runTodo({ ...defaultRunOptions, resume: true })}
              runPresets={runContext ? todoRunPresetNames(runSelections.run ?? loadLastTodoRunOptions('run', runContext), runContext) : []}
              planPresets={runContext ? todoRunPresetNames(runSelections.plan ?? loadLastTodoRunOptions('plan', runContext), runContext) : []}
              onRun={() => runTodo(runSelections.run ?? loadLastTodoRunOptions('run', runContext))}
              onPlan={() => runTodo(runSelections.plan ?? loadLastTodoRunOptions('plan', runContext))}

              onStop={stoppableAttempt ? stopRun : undefined}
              onAdvanced={setAdvancedMode}
              onVerify={() => patch({ status: 'verified' })}
              onToggleClosed={() => patch({ status: closed ? 'pending' : 'completed' })}
              onArchive={archiveTodo}
              archived={archived}
              onUnarchive={unarchiveTodo}
              onPushToGithub={pushToGithub}
              cmuxSession={cmuxSession}
            />}

            <div className="hidden min-w-0 flex-wrap items-center justify-end gap-1.5 md:flex">
              {/* While a run is live the cluster becomes what is true right now —
                  which phase, which model, how long, how much context — plus the
                  one action that applies. Otherwise: where the todo stands, and
                  the single control for the step that comes next. */}
              {sessionInProgress ? (
                <TodoRunStatusStrip
                  dir={dir}
                  sessionId={todo.sessionId}
                  phaseLabel={runningPhaseLabel}
                  stopping={sessionStop.isPending || stoppableAttempt?.stopping}
                  onStop={stoppableAttempt ? stopRun : undefined}
                />
              ) : !hosted && <TodoPhaseTicks todo={todo} />}
              {/* The open tab's own actions, such as Save. Definition of done brings the run control too, as it saves first. */}
              <div ref={setHeaderSlot} className="contents" />
              {!sessionInProgress && tab !== 'verification' && phaseButton()}
              <HeaderActionsMenu
                todo={todo}
                dir={dir}
                busy={busy}
                runBusy={runBusy}
                closed={closed}
                sessionInProgress={sessionInProgress}
                awaitingHumanAction={awaitingHumanAction}
                fullTodoId={fullTodoId}
                labels={visibleLabels}
                tags={tagIndex}
                transferTargets={transferTargets}
                canTransfer={!!onTransferred}
                parentCandidates={parentCandidates}
                hasChildren={childTodos.length > 0}
                onSetParent={parent => patch({ parent })}
                onRemoveParent={() => patch({ parent: '' })}
                showRunActions={false}
                showStatusPriority={false}
                showLabels={false}
                onCopy={copyFullId}
                onEditTitle={startEditTitle}
                onStatus={status => patch({ status })}
                onPriority={priority => patch({ priority })}
                onTransfer={transferTo}
                onResume={() => runTodo({ ...defaultRunOptions, resume: true })}
                onRun={() => runTodo(runSelections.run ?? loadLastTodoRunOptions('run', runContext))}
                onPlan={() => runTodo(runSelections.plan ?? loadLastTodoRunOptions('plan', runContext))}

                onStop={stoppableAttempt ? stopRun : undefined}
                onAdvanced={setAdvancedMode}
                onVerify={() => patch({ status: 'verified' })}
                onToggleClosed={() => patch({ status: closed ? 'pending' : 'completed' })}
                onArchive={archiveTodo}
                archived={archived}
                onUnarchive={unarchiveTodo}
                onPushToGithub={pushToGithub}
                cmuxSession={cmuxSession}
              />
            </div>

            <div className="todo-meta hidden min-w-0 flex-wrap items-center gap-2 text-xs text-muted-foreground md:col-span-2 md:flex">
              <StatusMenu
                value={todo.status}
                disabled={busy}
                compact
                onSelect={status => patch({ status })}
              />
              <PriorityMenu
                value={todo.priority}
                disabled={busy}
                compact
                onSelect={priority => patch({ priority })}
              />
              {todoVisibilityVisible(currentAuthMode()) && (
                <VisibilityMenu
                  value={todo.visibility ?? 'private'}
                  disabled={busy}
                  onSelect={visibility => patch({ visibility })}
                />
              )}
              {!hosted && <Button
                variant="ghost"
                type="button"
                onClick={copyFullId}
                title={copyState === 'copied' ? 'Copied' : 'Copy full issue ID'}
                aria-label={`Copy full issue ID: ${fullTodoId}`}
                className="hidden h-auto min-w-0 max-w-full items-center gap-1.5 rounded border border-border bg-muted/20 px-2 py-1 text-left font-mono text-[11px] hover:bg-muted md:flex"
              >
                {copyState === 'copied' ? (
                  <UiCheck className="shrink-0 text-muted-foreground" />
                ) : copyState === 'error' ? (
                  <UiError className="shrink-0 text-red-600" />
                ) : (
                  <UiCopy className="shrink-0 text-muted-foreground" />
                )}
                <span className="min-w-0 truncate" title={fullTodoId}>{fullTodoId}</span>
              </Button>}
              {hosted && copyState === 'copied' && <span role="status">ID copied</span>}
              {todo.externalIssue && <ExternalIssueLink issue={todo.externalIssue} />}
              <span className="hidden items-center gap-2 md:flex">
                {todo && (
                  <TodoTagField
                    todo={todo}
                    index={tagIndex}
                    counts={tagCounts}
                    disabled={busy}
                    onChange={labels => void patch({ labels })}
                  />
                )}
              </span>
              {copyState === 'error' && <span className="hidden text-red-600 md:block">Copy failed</span>}
            </div>
          </div>
          {archived && (
            <div className="mt-2 flex items-center gap-2 rounded border border-border bg-muted/50 px-2 py-1 text-xs text-muted-foreground">
              <span className="min-w-0 flex-1">Archived. Lists hide this todo; its status is kept.</span>
              <Button variant="outline" size="sm" className="h-6 px-2 text-xs" disabled={busy} onClick={unarchiveTodo}>
                Unarchive
              </Button>
            </div>
          )}
          {(error || runError) && <div className="mt-2 text-xs text-red-600">{error || runError}</div>}
        </div>
      </div>
      <TodoRunAdvancedDialog
        open={advancedMode !== null}
        onClose={() => setAdvancedMode(null)}
        onRun={submitAdvanced}
        loading={runBusy || verificationRun.isPending}
        initialMode={advancedMode ?? 'run'}
        nextStep={todo.lifecycle?.next ?? null}
        title={`${runContext?.lifecycle.steps.find(step => step.name === advancedMode)?.label ?? advancedMode ?? 'Run'} todo`}
        dir={dir}
        refID={todo.ref}
        reviewRequired={todo.status === 'review'}
        onChanged={onChanged}
        onLaunch={() => setTab('session')}
        branchChoice={todo.pr ? undefined : reusableBranch}
      />
      {archivePrompt && (
        <ArchiveParentDialog
          parentTitle={todo.title}
          openChildren={archivePrompt.openChildren}
          serverMessage={archivePrompt.serverMessage}
          onChoose={chooseArchiveChildren}
          onCancel={cancelArchive}
        />
      )}
      <TodoReviewBanner todo={todo} dir={dir} onChanged={onChanged} onLaunch={() => setTab('session')} />
      <TodoDetailTabs tab={tab} onSelect={next => { if (next !== tab && canLeave()) setTab(next); }} verification={verification} sessionAttempts={sessionAttemptCount} sandbox={sandboxRunsVisible(currentAuthMode()) && !!todo.id} />
      <div key={tab} className="todo-content flex min-h-0 flex-1 flex-col bg-muted/30">
        {tab === 'session' ? (
          sessionView
        ) : tab === 'plan' ? (
          <TodoPlan dir={dir} todo={todo} active={tab === 'plan'} onChanged={onChanged} actionsSlot={actionsSlot} />
        ) : tab === 'sandbox' && sandboxRunsVisible(currentAuthMode()) && todo.id ? (
          <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
            <TodoSandboxRuns todoId={todo.id} />
          </div>
        ) : tab === 'verification' ? (
          <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
            <TodoVerification
              key={todo.ref}
              onInvalidStep={setInvalidStep}
              dir={dir}
              todo={todo}
              onChanged={onChanged}
              attempts={verificationDetail}
              attemptsError={verificationError}
              actionsSlot={actionsSlot}
              runAction={sessionInProgress ? undefined : phaseButton}
            />
          </div>
        ) : (
          <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
            {loading ? (
              <div className="flex items-center gap-2 text-sm text-muted-foreground">
                <Spinner />
                Loading
              </div>
            ) : (
              <div className="todo-overview space-y-3">
                {editingBody ? (
                  <TodoBodyEditor
                    value={draftBody}
                    busy={busy}
                    onChange={setDraftBody}
                    onSave={saveBody}
                    onCancel={() => setEditingBody(false)}
                  />
                ) : hosted ? (
                  <div className="flex items-start gap-4">
                    <div className="min-w-0 flex-1">
                      {body ? <Markdown text={body} className="text-sm" /> : <button type="button" className="text-sm text-muted-foreground hover:text-primary" disabled={busy} onClick={startEditBody}>Add a description…</button>}
                    </div>
                    {body && <EditPencil label="Edit body" onClick={startEditBody} disabled={busy} />}
                  </div>
                ) : body ? (
                  <TodoSection
                    title="Body"
                    icon={UiMarkdown}
                    defaultOpen
                    resetKey={`${todo.ref}:body`}
                    action={<EditPencil label="Edit body" onClick={startEditBody} disabled={busy} />}
                  >
                    <Markdown text={body} className="text-sm" />
                  </TodoSection>
                ) : (
                  <TodoSection
                    title="Body"
                    icon={UiMarkdown}
                    defaultOpen
                    resetKey={`${todo.ref}:body-empty`}
                    action={<EditPencil label="Add body" onClick={startEditBody} disabled={busy} />}
                  >
                    <p className="text-sm text-muted-foreground">No body yet.</p>
                  </TodoSection>
                )}
                {!hosted && <TodoCommentBox closed={closed} busy={busy} sendsToSession={sessionInProgress} onComment={comment} />}
                <div className={hosted ? 'todo-relations' : 'contents'}>
                  {(childTodos.length > 0 || !todo.parentId) && (
                    <TodoChildren todo={todo} dir={dir} childTodos={childTodos} familyStatus={familyStatus} onOpenTodo={onOpenTodo} compactEmpty={hosted} />
                  )}
                  <TodoPRLink key={todo.ref} pr={todo.pr} disabled={busy || sessionInProgress} onSave={patch} />
                </div>
                {todo.pr && <TodoPRStatus key={todo.pr.url} pr={todo.pr} disabled={busy || runBusy || sessionInProgress} />}
                <TodoLinks key={`${todo.ref}:links`} todoRef={todo.ref} dir={dir} disabled={busy} onOpenTodo={onOpenTodo} />
                <TodoRunBranch
                  dir={dir}
                  todoRef={todo.ref}
                  renderActions={todo.pr ? undefined : latest => <TodoRunLandActions dir={dir} todoRef={todo.ref} todoTitle={todo.title} latest={latest} projectName={props.workspaces?.find(project => project.dir === dir)?.name} />}
                  events={events}
                  onPatch={patch}
                />
                {events.length > 0 && <TodoTimeline key={todo.ref} events={events} compact={hosted} />}
                {hosted && <TodoCommentBox closed={closed} busy={busy} sendsToSession={sessionInProgress} onComment={comment} />}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
