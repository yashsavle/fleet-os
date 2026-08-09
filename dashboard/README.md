# Fleet-OS dashboard

The React operator console reads fleet and mission state exclusively through `api-gateway`.
`VITE_API_BASE_URL` is injected at build time; components never call `fetch` directly, and one
WebSocket hook owns live state updates.

Run `make dashboard-check` for ESLint, strict TypeScript, component tests, and a production build.
The Compose UI is available at `http://127.0.0.1:13001` after `make dev`.
