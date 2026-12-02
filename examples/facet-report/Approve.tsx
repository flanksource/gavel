import { useState } from "react";

type Props = {
  data: { title: string; default?: { count?: number } };
  host: { emit(event: string, payload: unknown): void };
};

export default function Approve({ data, host }: Props) {
  const [count, setCount] = useState(data.default?.count ?? 1);
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        host.emit("submit", { count });
      }}
    >
      <h2>{data.title}</h2>
      <label>
        How many to publish
        <input type="number" min={1} value={count} onChange={(e) => setCount(Number(e.target.value))} />
      </label>
      <button type="submit">Publish</button>
      <button type="button" onClick={() => host.emit("cancel", null)}>Cancel</button>
    </form>
  );
}
