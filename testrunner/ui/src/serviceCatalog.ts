/** How a ready-made service is shown: its group, and its product's logo in clicky-ui's icon map. */
export interface CatalogEntry { name: string; label: string; group: string; logo?: string }

const GROUPS: Record<string, Record<string, [label: string, logo?: string]>> = {
  Databases: {
    postgres: ['Postgres', 'postgres'], mysql: ['MySQL', 'mysql'], mssql: ['SQL Server', 'sqlserver'], mongodb: ['MongoDB', 'mongodb'],
    clickhouse: ['ClickHouse', 'clickhouse'], redis: ['Redis', 'redis'], valkey: ['Valkey', 'valkey'],
  },
  Messaging: { rabbitmq: ['RabbitMQ', 'rabbitmq'], nats: ['NATS', 'nats'], activemq: ['ActiveMQ', 'activemq'], 'activemq-artemis': ['ActiveMQ Artemis', 'activemq'] },
  'Search and monitoring': {
    elasticsearch: ['Elasticsearch', 'elasticsearch'], opensearch: ['OpenSearch', 'opensearch'], prometheus: ['Prometheus', 'prometheus'], grafana: ['Grafana', 'grafana'],
    loki: ['Loki', 'loki'], jaeger: ['Jaeger', 'jaeger'], 'otel-collector': ['OpenTelemetry Collector', 'opentelemetry'],
  },
  'Cloud and storage': {
    'aws-emulator': ['AWS emulator', 'aws'], ministack: ['MiniStack (AWS)', 'aws'], silo: ['Silo (S3)', 'aws'], azurite: ['Azurite (Azure)', 'azure'],
    gcs: ['Google Cloud Storage', 'gcp'], 'fake-gcs-server': ['Fake GCS server', 'gcp'], rclone: ['Rclone'],
  },
  Kubernetes: { k3s: ['K3s', 'k3s'], kind: ['kind', 'k8s'], 'kube-apiserver': ['Kubernetes API server', 'k8s'] },
  'Developer tools': { gitea: ['Gitea', 'gitea'], ldap: ['LDAP', 'ldap'], trivy: ['Trivy', 'trivy'] },
};
const OTHER = 'Other';

export function catalogEntry(name: string): CatalogEntry {
  for (const [group, services] of Object.entries(GROUPS)) {
    const known = services[name];
    if (known) return { name, group, label: known[0], ...(known[1] ? { logo: known[1] } : {}) };
  }
  return { name, label: name, group: OTHER };
}

/** The services matching search, by group. One the server lists that has no group here is under Other. */
export function catalogGroups(names: readonly string[], search: string): { group: string; entries: CatalogEntry[] }[] {
  const wanted = search.trim().toLowerCase();
  const entries = names.map(catalogEntry).filter(entry => [entry.name, entry.label, entry.group].some(text => text.toLowerCase().includes(wanted)));
  return [...Object.keys(GROUPS), OTHER].flatMap(group => {
    const order = Object.keys(GROUPS[group] ?? {});
    const held = entries.filter(entry => entry.group === group).sort((a, b) => order.indexOf(a.name) - order.indexOf(b.name));
    return held.length > 0 ? [{ group, entries: held }] : [];
  });
}
