package internal

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/perf/benchstat"
)

func TestRunResult_HasDegradedResult(t *testing.T) {
	t.Run("time-based degradation", func(t *testing.T) {
		r := &RunResult{
			tables: []*benchstat.Table{
				{
					Metric: "ns/op",
					Rows: []*benchstat.Row{
						{
							PctDelta: 15.0,
							Change:   DegradingChange,
						},
					},
				},
			},
		}
		require.True(t, r.HasDegradedResult(10.0, false))
		require.False(t, r.HasDegradedResult(20.0, false))
	})

	t.Run("deterministic degradation with strict flag", func(t *testing.T) {
		r := &RunResult{
			tables: []*benchstat.Table{
				{
					Metric: "allocs/op",
					Rows: []*benchstat.Row{
						{
							PctDelta: 5.0,
							Change:   InsignificantChange, // benchstat didn't mark it
						},
					},
				},
			},
		}
		// Without strict flag, it should not be degraded because Change != DegradingChange
		require.False(t, r.HasDegradedResult(0.0, false))
		// With strict flag, it should be degraded because PctDelta > tolerance (0.0)
		require.True(t, r.HasDegradedResult(0.0, true))
		require.False(t, r.HasDegradedResult(10.0, true))
	})

	t.Run("deterministic degradation with B/op and strict flag", func(t *testing.T) {
		r := &RunResult{
			tables: []*benchstat.Table{
				{
					Metric: "B/op",
					Rows: []*benchstat.Row{
						{
							PctDelta: 20.0,
							Change:   InsignificantChange,
						},
					},
				},
			},
		}
		require.False(t, r.HasDegradedResult(10.0, false))
		require.True(t, r.HasDegradedResult(10.0, true))
	})

	t.Run("mixed metrics", func(t *testing.T) {
		r := &RunResult{
			tables: []*benchstat.Table{
				{
					Metric: "ns/op",
					Rows: []*benchstat.Row{
						{
							PctDelta: 5.0,
							Change:   InsignificantChange,
						},
					},
				},
				{
					Metric: "allocs/op",
					Rows: []*benchstat.Row{
						{
							PctDelta: 15.0,
							Change:   InsignificantChange,
						},
					},
				},
			},
		}
		// ns/op is below tolerance, and allocs/op is ignored without strict
		require.False(t, r.HasDegradedResult(10.0, false))
		// with strict, allocs/op is over tolerance
		require.True(t, r.HasDegradedResult(10.0, true))
	})
}
