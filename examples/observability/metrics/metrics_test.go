package metrics

import (
	"encoding/json"
	"expvar"
	"math"
	"runtime/metrics"
	"slices"
	"sync"
	"testing"
)

// tag::counter-observation[]
func TestCounters(t *testing.T) {
	var count expvar.Int
	var duration expvar.Float
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count.Add(1)
			duration.Add(0.5)
		}()
	}
	wg.Wait()
	if count.Value() != 4 || duration.Value() != 2 {
		t.Fatal("joined observations differ")
	}
}

// end::counter-observation[]

// tag::function-observation[]
func TestFunctionValue(t *testing.T) {
	var calls int
	value := expvar.Func(func() any {
		calls++
		return map[string]int{"jobs": 3}
	})
	var got map[string]int
	if err := json.Unmarshal([]byte(value.String()), &got); err != nil {
		t.Fatal(err)
	}
	if got["jobs"] != 3 || calls != 1 {
		t.Fatalf("value %v calls %d", got, calls)
	}
}

// end::function-observation[]

// tag::metric-discovery[]
func find(name string) (metrics.Description, bool) {
	for _, d := range metrics.All() {
		if d.Name == name {
			return d, true
		}
	}
	return metrics.Description{}, false
}

// end::metric-discovery[]

func TestMetricKinds(t *testing.T) {
	const name = "/gc/heap/allocs:bytes"
	d, ok := find(name)
	if !ok || d.Kind != metrics.KindUint64 || !d.Cumulative {
		t.Fatalf("description %v", d)
	}
	samples := []metrics.Sample{{Name: name}, {Name: "/book/nonexistent:events"}}
	metrics.Read(samples)
	if samples[0].Value.Kind() != metrics.KindUint64 || samples[1].Value.Kind() != metrics.KindBad {
		t.Fatal("unexpected metric kind")
	}
	before := samples[0].Value.Uint64()
	metrics.Read(samples)
	if samples[0].Value.Uint64() < before {
		t.Fatal("cumulative counter decreased")
	}
}

// tag::histogram-copy[]
func copyHistogram(v metrics.Value) ([]float64, []uint64) {
	h := v.Float64Histogram()
	return slices.Clone(h.Buckets), slices.Clone(h.Counts)
}

// end::histogram-copy[]

func TestHistogramSnapshot(t *testing.T) {
	const name = "/gc/pauses:seconds"
	d, ok := find(name)
	if !ok || d.Kind != metrics.KindFloat64Histogram {
		t.Fatalf("description %v", d)
	}
	samples := []metrics.Sample{{Name: name}}
	metrics.Read(samples)
	bounds, counts := copyHistogram(samples[0].Value)
	if len(bounds) != len(counts)+1 {
		t.Fatal("invalid bucket shape")
	}
	for i := 1; i < len(bounds); i++ {
		if math.IsNaN(bounds[i]) || bounds[i] <= bounds[i-1] {
			t.Fatal("unordered buckets")
		}
	}
	prior := slices.Clone(counts)
	metrics.Read(samples)
	if !slices.Equal(counts, prior) {
		t.Fatal("owned copy changed")
	}
}
