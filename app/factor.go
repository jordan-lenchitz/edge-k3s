package main

import (
	"context"
	"crypto/rand"
	"math/big"
	"sync"
	"time"
)

const (
	factorWorkBurst  = 2 * time.Millisecond
	factorSleepSlice = 48 * time.Millisecond
	factorHoldSolved = 15 * time.Second
	factorMaxHistory = 1
)

type factorHistoryItem struct {
	N          string `json:"n"`
	P          string `json:"p"`
	Q          string `json:"q"`
	Bits       int    `json:"bits"`
	DurationMs int64  `json:"duration_ms"`
	Iterations uint64 `json:"iterations"`
	SolvedAt   string `json:"solved_at"`
}

type factorSnapshot struct {
	Enabled     bool                `json:"enabled"`
	Difficulty  string              `json:"difficulty"`
	Status      string              `json:"status"` // "off", "thinking", "solved"
	N           string              `json:"n,omitempty"`
	P           string              `json:"p,omitempty"`
	Q           string              `json:"q,omitempty"`
	Bits        int                 `json:"bits,omitempty"`
	ElapsedMs   int64               `json:"elapsed_ms,omitempty"`
	Iterations  uint64              `json:"iterations,omitempty"`
	SolvedCount uint64              `json:"solved_count"`
	History     []factorHistoryItem `json:"history,omitempty"`
}

type factorWorker struct {
	mu          sync.Mutex
	enabled     bool
	difficulty  string
	status      string
	nStr        string
	pStr        string
	qStr        string
	bits        int
	startedAt   time.Time
	solvedDurMs int64
	iterations  uint64
	solvedCount uint64
	history     []factorHistoryItem

	cancel context.CancelFunc
	done   chan struct{}
}

func newFactorWorker() *factorWorker {
	return &factorWorker{
		difficulty: "medium",
		status:     "off",
	}
}

func primeBitsForDifficulty(diff string) int {
	switch diff {
	case "chill":
		return 32 // ~64-bit semiprime (~19-20 digits)
	case "spicy":
		return 40 // ~80-bit semiprime (~24 digits)
	default:
		return 36 // ~72-bit semiprime (~22 digits)
	}
}

func (fw *factorWorker) configure(enabled bool, difficulty string) {
	if difficulty == "" {
		difficulty = "medium"
	}

	fw.mu.Lock()
	// Already in desired state: no restart needed.
	if fw.enabled == enabled && (!enabled || fw.difficulty == difficulty) {
		fw.mu.Unlock()
		return
	}

	oldCancel := fw.cancel
	oldDone := fw.done
	fw.cancel = nil
	fw.done = nil
	fw.enabled = enabled
	fw.difficulty = difficulty
	if !enabled {
		fw.status = "off"
		fw.nStr = ""
		fw.pStr = ""
		fw.qStr = ""
		fw.bits = 0
		fw.iterations = 0
		fw.solvedDurMs = 0
	}
	fw.mu.Unlock()

	if oldCancel != nil {
		oldCancel()
		if oldDone != nil {
			<-oldDone
		}
	}

	if !enabled {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	fw.mu.Lock()
	// Guard against another concurrent configure call having changed enabled while we waited.
	if !fw.enabled || fw.difficulty != difficulty {
		fw.mu.Unlock()
		cancel()
		close(done)
		return
	}
	fw.cancel = cancel
	fw.done = done
	fw.mu.Unlock()

	go fw.runLoop(ctx, difficulty, done)
}

func (fw *factorWorker) stop() {
	fw.configure(false, fw.difficulty)
}

func (fw *factorWorker) snapshot() factorSnapshot {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	snap := factorSnapshot{
		Enabled:     fw.enabled,
		Difficulty:  fw.difficulty,
		Status:      fw.status,
		N:           fw.nStr,
		P:           fw.pStr,
		Q:           fw.qStr,
		Bits:        fw.bits,
		Iterations:  fw.iterations,
		SolvedCount: fw.solvedCount,
	}
	if fw.status == "thinking" && !fw.startedAt.IsZero() {
		snap.ElapsedMs = time.Since(fw.startedAt).Milliseconds()
	} else if fw.status == "solved" {
		snap.ElapsedMs = fw.solvedDurMs
	}
	if len(fw.history) > 0 {
		snap.History = make([]factorHistoryItem, len(fw.history))
		copy(snap.History, fw.history)
	}
	return snap
}

func (fw *factorWorker) runLoop(ctx context.Context, difficulty string, done chan struct{}) {
	defer close(done)
	pBits := primeBitsForDifficulty(difficulty)

	for {
		if ctx.Err() != nil {
			return
		}

		n, err := generateSemiprime(ctx, pBits)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			if !sleepCtx(ctx, time.Second) {
				return
			}
			continue
		}

		started := time.Now()
		nStr := n.String()
		nBits := n.BitLen()

		fw.mu.Lock()
		fw.status = "thinking"
		fw.nStr = nStr
		fw.pStr = ""
		fw.qStr = ""
		fw.bits = nBits
		fw.startedAt = started
		fw.solvedDurMs = 0
		fw.iterations = 0
		fw.mu.Unlock()

		factor, iters, ok := brentFactor(ctx, n, func(curIters uint64) {
			fw.mu.Lock()
			if fw.status == "thinking" && fw.nStr == nStr {
				fw.iterations = curIters
			}
			fw.mu.Unlock()
		})
		if !ok || factor == nil {
			return
		}

		other := new(big.Int).Quo(n, factor)
		p, q := factor, other
		if p.Cmp(q) > 0 {
			p, q = q, p
		}
		durMs := time.Since(started).Milliseconds()
		if durMs < 1 {
			durMs = 1
		}

		item := factorHistoryItem{
			N:          nStr,
			P:          p.String(),
			Q:          q.String(),
			Bits:       nBits,
			DurationMs: durMs,
			Iterations: iters,
			SolvedAt:   time.Now().UTC().Format(time.RFC3339),
		}

		fw.mu.Lock()
		fw.status = "solved"
		fw.pStr = item.P
		fw.qStr = item.Q
		fw.solvedDurMs = durMs
		fw.iterations = iters
		fw.solvedCount++
		fw.history = append([]factorHistoryItem{item}, fw.history...)
		if len(fw.history) > factorMaxHistory {
			fw.history = fw.history[:factorMaxHistory]
		}
		fw.mu.Unlock()

		if !sleepCtx(ctx, factorHoldSolved) {
			return
		}
	}
}

func generateSemiprime(ctx context.Context, primeBits int) (*big.Int, error) {
	p, err := rand.Prime(rand.Reader, primeBits)
	if err != nil {
		return nil, err
	}
	if !sleepCtx(ctx, factorSleepSlice) {
		return nil, ctx.Err()
	}
	var q *big.Int
	for range 8 {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		q, err = rand.Prime(rand.Reader, primeBits)
		if err != nil {
			return nil, err
		}
		if p.Cmp(q) != 0 {
			break
		}
		if !sleepCtx(ctx, factorSleepSlice) {
			return nil, ctx.Err()
		}
	}
	return new(big.Int).Mul(p, q), nil
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// brentFactor finds a non-trivial factor of composite n using Brent's variant of
// Pollard's rho with batched GCDs and cooperative duty-cycling so it never starves
// the e2-micro pod.
func brentFactor(ctx context.Context, n *big.Int, onProgress func(uint64)) (*big.Int, uint64, bool) {
	if n.Bit(0) == 0 {
		return big.NewInt(2), 1, true
	}

	one := big.NewInt(1)
	nMinusOne := new(big.Int).Sub(n, one)
	var totalIters uint64

	// Reusable scratch big.Ints to keep heap allocations near zero in the hot loop.
	y := new(big.Int)
	c := new(big.Int)
	x := new(big.Int)
	ys := new(big.Int)
	q := new(big.Int)
	g := new(big.Int)
	diff := new(big.Int)
	tmp := new(big.Int)

	const batchSize uint64 = 128
	burstStart := time.Now()

	for attempt := 0; attempt < 32; attempt++ {
		if ctx.Err() != nil {
			return nil, totalIters, false
		}

		// Pick random y, c in [1, n-1].
		ry, err := rand.Int(rand.Reader, nMinusOne)
		if err != nil {
			ry = big.NewInt(int64(attempt + 2))
		}
		rc, err := rand.Int(rand.Reader, nMinusOne)
		if err != nil {
			rc = big.NewInt(int64(attempt + 1))
		}
		y.Add(ry, one)
		c.Add(rc, one)

		g.SetUint64(1)
		q.SetUint64(1)
		var r uint64 = 1

		for g.Cmp(one) == 0 {
			x.Set(y)
			for i := uint64(0); i < r; i++ {
				// y = (y*y + c) mod n
				tmp.Mul(y, y)
				tmp.Add(tmp, c)
				y.Mod(tmp, n)
				totalIters++
				if totalIters&255 == 0 {
					if time.Since(burstStart) >= factorWorkBurst {
						if onProgress != nil {
							onProgress(totalIters)
						}
						if !sleepCtx(ctx, factorSleepSlice) {
							return nil, totalIters, false
						}
						burstStart = time.Now()
					}
				}
			}

			var k uint64
			for k < r && g.Cmp(one) == 0 {
				ys.Set(y)
				limit := batchSize
				if r-k < limit {
					limit = r - k
				}
				for i := uint64(0); i < limit; i++ {
					tmp.Mul(y, y)
					tmp.Add(tmp, c)
					y.Mod(tmp, n)

					diff.Sub(x, y)
					if diff.Sign() < 0 {
						diff.Neg(diff)
					}
					tmp.Mul(q, diff)
					q.Mod(tmp, n)
					totalIters++
				}
				g.GCD(nil, nil, q, n)
				k += limit

				if time.Since(burstStart) >= factorWorkBurst {
					if onProgress != nil {
						onProgress(totalIters)
					}
					if !sleepCtx(ctx, factorSleepSlice) {
						return nil, totalIters, false
					}
					burstStart = time.Now()
				}
			}
			r <<= 1
		}

		if g.Cmp(n) == 0 {
			for {
				tmp.Mul(ys, ys)
				tmp.Add(tmp, c)
				ys.Mod(tmp, n)
				diff.Sub(x, ys)
				if diff.Sign() < 0 {
					diff.Neg(diff)
				}
				g.GCD(nil, nil, diff, n)
				totalIters++
				if g.Cmp(one) > 0 {
					break
				}
				if totalIters&63 == 0 {
					if time.Since(burstStart) >= factorWorkBurst {
						if onProgress != nil {
							onProgress(totalIters)
						}
						if !sleepCtx(ctx, factorSleepSlice) {
							return nil, totalIters, false
						}
						burstStart = time.Now()
					}
				}
			}
		}

		if g.Cmp(one) > 0 && g.Cmp(n) < 0 {
			return new(big.Int).Set(g), totalIters, true
		}
	}

	return nil, totalIters, false
}

func formatIntWithCommas(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b []byte
	rem := n % 3
	if rem > 0 {
		b = append(b, s[:rem]...)
	}
	for i := rem; i < n; i += 3 {
		if len(b) > 0 {
			b = append(b, ',')
		}
		b = append(b, s[i:i+3]...)
	}
	return string(b)
}
