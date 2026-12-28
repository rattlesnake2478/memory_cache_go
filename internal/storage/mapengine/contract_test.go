package mapengine_test

import (
	"testing"

	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage/mapengine"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage/storagetest"
)

func TestMapEngineContract(t *testing.T) {
	storagetest.RunContractTestsWithClock(t, func(clock storage.Clock) storage.Engine {
		return mapengine.New(mapengine.WithClock(clock))
	})
}

func TestMapEngineLegacyContract(t *testing.T) {
	storagetest.RunContractTests(t, func() storage.Engine {
		return mapengine.New()
	})
}
