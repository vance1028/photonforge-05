package integration

import (
	"errors"
	"testing"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func resultWorkflow(t *testing.T) (*service.Service, *repository.Postgres, string, string, string, string) {
	t.Helper()
	pool, ctx := openDatabase(t)
	t.Cleanup(pool.Close)
	field := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	recorder := insertCalibrationOperator(t, ctx, pool, "gas_reading_calibration_operator")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "result-case_record"}, service.CreateTestProgramRequest{
		Code: "RESULT-PLAN", Name: "Result case_record", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: field,
		ChipLots: []repository.ChipLotInput{{Code: "RESULT-SITE", TestbedSlot: "Lab", RequiredCycles: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ScheduleTestProgram(ctx, service.RequestMeta{RequestID: "schedule"}, case_record.TestProgram.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivateTestProgram(ctx, service.RequestMeta{RequestID: "completeing"}, case_record.TestProgram.ID, 2); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, 2)
	for i, code := range []string{"RESULT-SAMPLE-1", "RESULT-SAMPLE-2"} {
		task, err := svc.CreateMeasurementJob(ctx, service.RequestMeta{RequestID: code}, repository.MeasurementJobInput{CaseID: case_record.TestProgram.ID, ChipLotID: case_record.ChipLotIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.CompleteMeasurementJob(ctx, service.RequestMeta{RequestID: "complete"}, task.ID, 1); err != nil {
			t.Fatal(err)
		}
		if err := svc.ProbeTransferChecked(ctx, service.RequestMeta{RequestID: "probe_transfer"}, repository.ProbeTransferInput{MeasurementJobID: task.ID, To: field, Location: "Field", RecordedAt: now}, 2); err != nil {
			t.Fatal(err)
		}
		from := field
		if err := svc.AcceptChecked(ctx, service.RequestMeta{RequestID: "receive"}, repository.ProbeTransferInput{MeasurementJobID: task.ID, From: &from, To: recorder, Location: "Lab", RecordedAt: now.Add(time.Duration(i+1) * time.Minute)}, 3); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	return svc, repository.NewPostgres(pool), recorder, ids[0], ids[1], case_record.TestProgram.ID
}

func assertConflict(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestCalibrationRunCompletionRequiresReviewedOpticalReadings(t *testing.T) {
	svc, _, _, first, _, _ := resultWorkflow(t)
	case_recordBatchID, err := svc.CreateCalibrationRun(t.Context(), service.RequestMeta{RequestID: "case_recordBatch"}, repository.CalibrationRunInput{Code: "PENDING-BATCH", Method: "metals", Capacity: 1}, []string{first})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StartCalibrationRun(t.Context(), service.RequestMeta{RequestID: "start"}, case_recordBatchID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteCalibrationRun(t.Context(), service.RequestMeta{RequestID: "complete"}, case_recordBatchID, 2); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
