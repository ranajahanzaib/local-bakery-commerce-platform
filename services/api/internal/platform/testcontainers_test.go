//go:build testcontainers

package platform

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestContainerCapacity(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	container, err := postgres.Run(ctx, "postgres:18-alpine", postgres.WithDatabase("porchloaf"), postgres.WithUsername("porch"), postgres.WithPassword("porch"), postgres.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	defer testcontainers.TerminateContainer(container)
	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_DATABASE_URL", url)
	TestCapacityConcurrent(t)
}
