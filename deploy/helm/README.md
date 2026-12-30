# Fleet-OS on local k3s

Run from the repository root with Docker Desktop (containerd image store and cross-platform
emulation), Buildx, Helm, kubectl and k3d. Stop Compose first to free memory and ports.
Allow several minutes for the first build and import. The cluster uses port 16550 on loopback.

```sh
docker compose -f deploy/compose/dev.yml stop
sh deploy/helm/build.sh
sh deploy/helm/local.sh create
sh deploy/helm/local.sh import
sh deploy/helm/local.sh install
sh deploy/helm/local.sh smoke
```

The wrapper stages SQL, monitoring configuration and dashboards in the ignored
`.artifacts/fleet-os` directory. Use `sh deploy/helm/local.sh lint` to render without a cluster.
The smoke test dispatches a real simulated mission, checks heartbeats and ClickHouse rows for
three robots, then injects and resolves a synthetic alert. Run it after the robots register.

Run each forward in its own terminal and open http://127.0.0.1:13001:

```sh
kubectl --kubeconfig .artifacts/kubeconfig -n fleetos port-forward svc/api-gateway 18085:8080
kubectl --kubeconfig .artifacts/kubeconfig -n fleetos port-forward svc/dashboard 13001:8080
```

Stop forwards with Ctrl+C and pause with `k3d cluster stop fleetos`. Resume with
`k3d cluster start fleetos`. The databases are ephemeral, so expect a fresh fleet after restart.
After rebuilding and importing changed local tags, restart the affected deployments with
`kubectl --kubeconfig .artifacts/kubeconfig -n fleetos rollout restart deployment/NAME`.

The local chart includes demo credentials and private plaintext services. Never use it for
cloud deployment. Keep the kubeconfig private. On main, the images workflow targets
`ghcr.io/yashsavle/fleet-os/<service>:<commit-sha>` for linux/arm64 and linux/amd64.
The dashboard image defaults to the forwarded gateway. Set Bake's API_URL at build time
for a different gateway and configure its allowed origin accordingly.
