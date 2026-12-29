# Fleet-OS robot stack

The Phase 0 robot stack is deliberately independent of ROS 2. It provides the lite motion
backend and MQTT edge agent used in CI. Later ROS 2 and high-fidelity backends must remain
inside this directory and preserve the Protobuf-over-MQTT fleet boundary.

Compose robots start idle. Dispatch a transport mission from http://127.0.0.1:13001
to move one robot. The agent rejects retained, stale and out-of-order commands and
stops on the next simulation tick after a one-second command timeout.
