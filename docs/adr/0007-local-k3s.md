# 0007 — Rehearse the demo on isolated k3s

Use one k3d server and a dedicated kubeconfig to exercise the Helm release on a laptop.
Stage the existing Compose SQL, dashboards and monitoring configuration alongside the chart.
Keep all services ClusterIP-only and port-forward the console and gateway on loopback.
Reuse the robot runtime for the fault manager and the existing integration probes for acceptance.

Build the Go binaries with the native compiler targeting each Linux architecture. Compile web
assets once on the builder architecture. Bake can publish in parallel on CI, while the local
wrapper serializes targets to limit peak memory.

This release is disposable. Losing a database pod loses its data. The local broker, demo
passwords and anonymous Grafana are unsuitable for a public cluster. Persistence, TLS,
authentication, resource sizing and tenancy checks are gates for a separate cloud profile.
