package tts

import (
	"context"
	"database/sql"
	"time"
)

type Usage struct {
	DailyChars    int64 `json:"dailyChars"`
	MonthlyChars  int64 `json:"monthlyChars"`
	TotalMicroUSD int64 `json:"totalMicroUsd"`
}

type PublicConfig struct {
	Enabled             bool    `json:"enabled"`
	Voices              []Voice `json:"voices,omitempty"`
	Styles              []Style `json:"styles,omitempty"`
	DefaultStyle        string  `json:"defaultStyle,omitempty"`
	DefaultVoice        string  `json:"defaultVoice,omitempty"`
	DailyCharLimit      *int64  `json:"dailyCharLimit,omitempty"`
	MonthlyCharLimit    *int64  `json:"monthlyCharLimit,omitempty"`
	TotalBudgetMicroUSD *int64  `json:"totalBudgetMicroUsd,omitempty"`
	ExpiresAt           string  `json:"expiresAt,omitempty"`
	Expired             *bool   `json:"expired,omitempty"`
	Usage               *Usage  `json:"usage,omitempty"`
}

func (s *Service) PublicConfig(ctx context.Context) (PublicConfig, error) {
	if !s.Enabled() {
		return PublicConfig{}, nil
	}
	now := s.now()
	usage, err := readUsage(ctx, s.db.Read, periodsAt(now))
	if err != nil {
		return PublicConfig{}, err
	}
	expired := s.expired(now)
	limits := s.cfg
	cfg := PublicConfig{
		Enabled: true, Voices: make([]Voice, 0, len(voices)), DefaultVoice: s.cfg.DefaultVoice,
		DailyCharLimit: &limits.DailyCharLimit, MonthlyCharLimit: &limits.MonthlyCharLimit,
		TotalBudgetMicroUSD: &limits.TotalBudgetMicroUSD, Expired: &expired, Usage: &usage,
	}
	for _, voice := range voices {
		if voice.available(s.cfg.EnableGemini) {
			cfg.Voices = append(cfg.Voices, voice)
		}
	}
	if s.cfg.EnableGemini {
		cfg.Styles = append([]Style(nil), styles...)
		cfg.DefaultStyle = defaultStyle
	}
	if !s.cfg.ExpiresAt.IsZero() {
		cfg.ExpiresAt = s.cfg.ExpiresAt.In(beijing).Add(-time.Second).Format(time.DateOnly)
	}
	return cfg, nil
}

func periodsAt(now time.Time) [3]string {
	now = now.In(beijing)
	return [3]string{"day:" + now.Format(time.DateOnly), "month:" + now.Format("2006-01"), "total"}
}

func readUsage(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, periods [3]string) (Usage, error) {
	var usage Usage
	err := db.QueryRowContext(ctx, `
		SELECT coalesce(max(CASE WHEN period=?1 THEN chars END),0),
		       coalesce(max(CASE WHEN period=?2 THEN chars END),0),
		       coalesce(max(CASE WHEN period=?3 THEN micro_usd END),0)
		FROM tts_usage WHERE period IN (?1, ?2, ?3)
	`, periods[0], periods[1], periods[2]).Scan(&usage.DailyChars, &usage.MonthlyChars, &usage.TotalMicroUSD)
	return usage, err
}

func (s *Service) expired(now time.Time) bool {
	return !s.cfg.ExpiresAt.IsZero() && !now.Before(s.cfg.ExpiresAt)
}

func (s *Service) reserve(ctx context.Context, now time.Time, periods [3]string, chars, cost int64) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	u, err := readUsage(ctx, tx, periods)
	if err != nil {
		return err
	}
	if s.cfg.DailyCharLimit <= 0 || chars > s.cfg.DailyCharLimit-u.DailyChars ||
		s.cfg.MonthlyCharLimit <= 0 || chars > s.cfg.MonthlyCharLimit-u.MonthlyChars ||
		s.cfg.TotalBudgetMicroUSD <= 0 || cost > s.cfg.TotalBudgetMicroUSD-u.TotalMicroUSD {
		return ErrQuotaExceeded
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tts_usage(period, chars, micro_usd, updated_at) VALUES
			(?1, ?4, ?5, ?6), (?2, ?4, ?5, ?6), (?3, ?4, ?5, ?6)
		ON CONFLICT(period) DO UPDATE SET chars=chars+excluded.chars,
			micro_usd=micro_usd+excluded.micro_usd, updated_at=excluded.updated_at
	`, periods[0], periods[1], periods[2], chars, cost, now.UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) refund(periods [3]string, chars, cost int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// 同一条更新语句原子退回原始周期中的预扣。
	_, _ = s.db.Write.ExecContext(ctx, `
		UPDATE tts_usage SET chars=chars-?, micro_usd=micro_usd-?, updated_at=?
		WHERE period IN (?, ?, ?)
	`, chars, cost, s.now().UnixMilli(), periods[0], periods[1], periods[2])
}
