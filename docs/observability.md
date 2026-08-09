# Local observability

Fleet-OS provisions observability as part of the normal Compose stack. Prometheus scrapes the
telemetry ingester and sink every five seconds. Grafana starts with Prometheus and ClickHouse
data sources plus two version-controlled dashboards:

- **Fleet overview:** active robot count, end-to-end telemetry rates, per-robot battery, and the
  latest pose, velocity, operating state, and faults.
- **Robot detail:** a robot selector with current state, battery history, and position history.

Start the stack:

```bash
make dev
```

Open:

- Grafana: <http://127.0.0.1:13000/d/fleet-overview>
- Prometheus: <http://127.0.0.1:19090>
- Raw ingester metrics: <http://127.0.0.1:18080/metrics>
- Raw sink metrics: <http://127.0.0.1:18081/metrics>

Grafana allows anonymous local viewing. Administrative access uses `admin` /
`fleetos-local-only`; this credential is intentionally limited to the private development
stack. A cloud deployment must use authenticated access and managed secrets.

`make integration-lite` verifies both Prometheus targets are healthy, the Fleet-OS metrics are
queryable, the Grafana data sources pass their health checks, and both dashboards are
provisioned.
