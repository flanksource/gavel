type Row = { country: string; messages: number; open: number };

export default function Report({ data }: { data: { title: string; rows: Row[] } }) {
  return (
    <main>
      <h1 id="title">{data.title}</h1>
      <table>
        <thead>
          <tr><th>Country</th><th>Messages</th><th>Open</th></tr>
        </thead>
        <tbody>
          {data.rows.map((r) => (
            <tr key={r.country}><td>{r.country}</td><td>{r.messages}</td><td>{r.open}</td></tr>
          ))}
        </tbody>
      </table>
    </main>
  );
}
