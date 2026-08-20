package repository

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (p *Postgres) StartCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, p.pool, id, domain.CalibrationRunRunning, version)
}
func (p *Postgres) CompleteCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, p.pool, id, domain.CalibrationRunCompleted, version)
}
func (p *Postgres) CancelCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, p.pool, id, domain.CalibrationRunCancelled, version)
}
func (t *transaction) StartCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, t.tx, id, domain.CalibrationRunRunning, version)
}
func (t *transaction) CompleteCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, t.tx, id, domain.CalibrationRunCompleted, version)
}
func (t *transaction) CancelCalibrationRun(ctx context.Context, id string, version int64) error {
	return changeCalibrationRun(ctx, t.tx, id, domain.CalibrationRunCancelled, version)
}

func changeCalibrationRun(ctx context.Context, q sqler, id string, status domain.CalibrationRunStatus, version int64) error {
	if status == domain.CalibrationRunCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE calibration_runs SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM optical_readings WHERE calibration_run_id=$1)
			RETURNING id
		), restored AS (
			UPDATE measurement_jobs s SET status='accepted',version=version+1
			FROM calibration_run_items bs, changed
			WHERE bs.calibration_run_id=changed.id AND s.id=bs.measurement_job_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel case_recordBatch: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.CalibrationRunRunning:
		allowedFrom = []string{string(domain.CalibrationRunQueued)}
	case domain.CalibrationRunCompleted:
		allowedFrom = []string{string(domain.CalibrationRunRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	if status == domain.CalibrationRunCompleted {
		// 完成门禁：批次内每项任务都必须存在已复核读数（reviewed_at 非空，
		// 即 verified 或 rejected）。任一任务缺读数或读数仍 pending 都不得完成、
		// 不得进入报告复核。校验与状态变更在同一条 UPDATE 中原子完成；任一条件
		// 不满足则影响 0 行，返回 ErrConflict，事务回滚，不写入任何审计记录。
		result, err := q.Exec(ctx, `UPDATE calibration_runs SET status='completed',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status='running'
			AND NOT EXISTS (
				SELECT 1 FROM calibration_run_items i
				WHERE i.calibration_run_id = $1
				AND NOT EXISTS (
					SELECT 1 FROM optical_readings r
					WHERE r.measurement_job_id = i.measurement_job_id
					AND r.calibration_run_id = $1
					AND r.reviewed_at IS NOT NULL
				)
			)`, id, version)
		if err != nil {
			return fmt.Errorf("complete case_recordBatch: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE calibration_runs SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change case_recordBatch: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
