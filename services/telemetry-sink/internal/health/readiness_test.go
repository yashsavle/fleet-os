package health

import "testing"

func TestReadinessRequiresBothDependencies(t *testing.T) {
	readiness := &Readiness{}
	if readiness.Ready() {
		t.Fatal("new readiness unexpectedly ready")
	}
	readiness.SetKafka(true)
	if readiness.Ready() {
		t.Fatal("Kafka alone should not be ready")
	}
	readiness.SetClickHouse(true)
	if !readiness.Ready() {
		t.Fatal("both dependencies should be ready")
	}
	readiness.SetKafka(false)
	if readiness.Ready() {
		t.Fatal("lost Kafka dependency should be unready")
	}
}
