package domain

import "testing"

func FuzzAllocate(f *testing.F) {
	f.Add("EQUAL", int64(1000), 3.0, 0.0, 0.0)
	f.Add("SHARES", int64(30001), 2.0, 1.0, 0.0)
	f.Add("PERCENTAGE", int64(999), 33.3, 33.3, 33.4)
	f.Add("EXACT", int64(100), 40.0, 60.0, 0.0)
	f.Add("SHARES", int64(30061), -6.0, 9.0, 0.0)
	f.Fuzz(func(t *testing.T, strategy string, total int64, a, b, c float64) {
		inputs := []AllocationInput{{UserID: "a", Value: a}, {UserID: "b", Value: b}, {UserID: "c", Value: c}}
		splits, err := Allocate(AllocationType(strategy), total, inputs)
		if err != nil {
			return
		}
		var sum int64
		for _, s := range splits {
			sum += s.Amount.Int64()
		}
		if sum != total {
			t.Fatalf("%s split of %d over %v sums to %d", strategy, total, []float64{a, b, c}, sum)
		}
	})
}

func FuzzSimplifyDebts(f *testing.F) {
	f.Add(int64(500), int64(-200))
	f.Add(int64(0), int64(0))
	f.Fuzz(func(t *testing.T, a, b int64) {
		const limit = 1 << 40
		if a > limit || a < -limit || b > limit || b < -limit {
			return
		}
		balances := map[UserID]int64{"a": a, "b": b, "c": -(a + b)}
		left := map[UserID]int64{"a": a, "b": b, "c": -(a + b)}
		for _, tx := range SimplifyDebts(balances) {
			if tx.Amount <= 0 {
				t.Fatalf("non-positive transfer %+v for %v", tx, balances)
			}
			left[tx.From] += tx.Amount
			left[tx.To] -= tx.Amount
		}
		for u, v := range left {
			if v != 0 {
				t.Fatalf("%s still owes %d after settling %v", u, v, balances)
			}
		}
	})
}
