import { useState } from 'react';
import type { TodoDetailView } from '../../routes';
import { TodoDetail, type TodoDetailProps } from './TodoDetail';

// StatefulTodoDetail stands in for the router in tests: it owns the detail
// view the way App's route state does, and reports each change with its
// history mode.
export function StatefulTodoDetail({
  initialView = {},
  onViewChange,
  ...props
}: Omit<TodoDetailProps, 'view' | 'onViewChange' | 'invalidStep' | 'onInvalidStep'> & {
  initialView?: TodoDetailView;
  onViewChange?: TodoDetailProps['onViewChange'];
}) {
  const [view, setView] = useState(initialView);
  const [invalidStep, setInvalidStep] = useState(false);
  return (
    <TodoDetail
      {...props}
      invalidStep={invalidStep}
      onInvalidStep={setInvalidStep}
      view={view}
      onViewChange={(next, mode) => {
        setView(next);
        onViewChange?.(next, mode);
      }}
    />
  );
}
