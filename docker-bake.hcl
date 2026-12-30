variable "REGISTRY" {
  default = "fleetos"
}
variable "TAG" {
  default = "local"
}
variable "API_URL" {
  default = "http://127.0.0.1:18085/api/v1"
}
group "default" {
  targets = ["api-gateway","fleet-registry","mission-scheduler","telemetry-ingester","telemetry-sink","dashboard","robot-agent","grafana"]
}
target "base" {
  context = "."
  platforms = ["linux/amd64", "linux/arm64"]
  labels = {"org.opencontainers.image.source" = "https://github.com/yashsavle/fleet-os"}
}
target "api-gateway" {
  inherits = ["base"]
  dockerfile = "services/api-gateway/Dockerfile"
  tags = ["${REGISTRY}/api-gateway:${TAG}"]
}
target "fleet-registry" {
  inherits = ["base"]
  dockerfile = "services/fleet-registry/Dockerfile"
  tags = ["${REGISTRY}/fleet-registry:${TAG}"]
}
target "mission-scheduler" {
  inherits = ["base"]
  dockerfile = "services/mission-scheduler/Dockerfile"
  tags = ["${REGISTRY}/mission-scheduler:${TAG}"]
}
target "telemetry-ingester" {
  inherits = ["base"]
  dockerfile = "services/telemetry-ingester/Dockerfile"
  tags = ["${REGISTRY}/telemetry-ingester:${TAG}"]
}
target "telemetry-sink" {
  inherits = ["base"]
  dockerfile = "services/telemetry-sink/Dockerfile"
  tags = ["${REGISTRY}/telemetry-sink:${TAG}"]
}
target "dashboard" {
  inherits = ["base"]
  dockerfile = "dashboard/Dockerfile"
  tags = ["${REGISTRY}/dashboard:${TAG}"]
  args = { VITE_API_BASE_URL = API_URL }
}
target "robot-agent" {
  inherits = ["base"]
  dockerfile = "robot/agent/Dockerfile"
  tags = ["${REGISTRY}/robot-agent:${TAG}"]
  target = "runtime"
}
target "grafana" {
  inherits = ["base"]
  dockerfile = "deploy/grafana/Dockerfile"
  tags = ["${REGISTRY}/grafana:${TAG}"]
}
