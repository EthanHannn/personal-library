package management

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"
)

func TestReserveSpacesConcurrentRequestsForSameSource(t *testing.T) {
	m, _ := fixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	const workers = 5
	const interval = 50 * time.Millisecond
	start := make(chan struct{})
	type reservation struct {
		at  time.Time
		err error
	}
	results := make(chan reservation, workers)
	for range workers {
		go func() {
			<-start
			err := m.Remote.reserve(ctx, "qidian", interval)
			results <- reservation{time.Now(), err}
		}()
	}
	close(start)
	times := make([]time.Time, 0, workers)
	for range workers {
		result := <-results
		if result.err != nil {
			t.Fatal(result.err)
		}
		times = append(times, result.at)
	}
	slices.SortFunc(times, time.Time.Compare)
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap < interval {
			t.Fatalf("预约间隔为 %v，期望至少 %v", gap, interval)
		}
	}
}

func TestReserveRespectsCooldownAddedWhileWaiting(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"HTTP429", 429, "limited"},
		{"WAF", 200, "<title>Just a moment</title>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := fixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			const interval = 250 * time.Millisecond
			m.Remote.Interval = interval
			requested := make(chan struct{})
			release := make(chan struct{})
			m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
				close(requested)
				select {
				case <-r.Context().Done():
					return nil, r.Context().Err()
				case <-release:
					return response(tc.status, []byte(tc.body)), nil
				}
			})
			first := make(chan error, 1)
			waiting := make(chan error, 1)
			go func() {
				_, err := m.Remote.Get(ctx, "qidian", "https://m.qidian.com/book/123/", 1024)
				first <- err
			}()
			select {
			case <-requested:
			case err := <-first:
				t.Fatalf("首个请求未发出：%v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			go func() { waiting <- m.Remote.reserve(ctx, "qidian", interval) }()
			select {
			case err := <-waiting:
				t.Fatalf("第二个预约未等待：%v", err)
			case <-time.After(20 * time.Millisecond):
			}
			beforeCooldown := time.Now()
			close(release)
			var blocked *BlockedError
			if err := <-first; !errors.As(err, &blocked) || blocked.Until < beforeCooldown.Add(6*time.Hour).UnixMilli() {
				t.Fatalf("首个请求未进入六小时冷却：%v", err)
			}
			var waitingBlocked *BlockedError
			if err := <-waiting; !errors.As(err, &waitingBlocked) || waitingBlocked.Until != blocked.Until {
				t.Fatalf("等待中的预约未遵守冷却：%v", err)
			}
			var next int64
			if err := m.DB.Read.QueryRowContext(ctx, `SELECT next_at FROM source_cooldowns WHERE source='qidian'`).Scan(&next); err != nil || next != blocked.Until {
				t.Fatalf("冷却截止时间为 %d，期望 %d，查询错误 %v", next, blocked.Until, err)
			}
		})
	}
}

func TestCooldownInsertsMissingRowAndPreservesLaterDeadline(t *testing.T) {
	m, _ := fixture(t)
	ctx := t.Context()
	const source = "qidian"
	var blocked *BlockedError
	if err := m.Remote.cooldown(ctx, source, "来源限制访问"); !errors.As(err, &blocked) {
		t.Fatal(err)
	}
	var next int64
	if err := m.DB.Read.QueryRowContext(ctx, `SELECT next_at FROM source_cooldowns WHERE source=?`, source).Scan(&next); err != nil || next != blocked.Until {
		t.Fatalf("缺失的冷却记录未写入：%d, %v", next, err)
	}
	later := time.Now().Add(7 * time.Hour).UnixMilli()
	if _, err := m.DB.Write.ExecContext(ctx, `UPDATE source_cooldowns SET next_at=? WHERE source=?`, later, source); err != nil {
		t.Fatal(err)
	}
	if err := m.Remote.cooldown(ctx, source, "来源限制访问"); !errors.As(err, &blocked) || blocked.Until != later {
		t.Fatalf("已有冷却被缩短：%+v", blocked)
	}
}
