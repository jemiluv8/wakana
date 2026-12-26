package api

import (
	"context"
	"errors"
	"time"

	"github.com/muety/wakapi/internal/jobs"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services/imports"
	"github.com/riverqueue/river"
	"gorm.io/gorm"
)

type WakatimeImportArgs struct {
	UserID      string    `json:"user_id"`
	From        time.Time `json:"from"`
	To          time.Time `json:"to"`
	ForceLegacy bool      `json:"force_legacy"`
}

func (WakatimeImportArgs) Kind() string { return "wakatime_import" }

// EnqueueWakatimeImport uses the user's saved integration credentials when a
// worker claims the job. Credentials never need to be written to River.
func (a *APIv1) EnqueueWakatimeImport(ctx context.Context, args WakatimeImportArgs) error {
	if args.UserID == "" || args.To.Before(args.From) {
		return errors.New("invalid WakaTime import request")
	}
	args.From = args.From.UTC()
	args.To = args.To.UTC()
	opts := jobs.UniqueActive(true)
	opts.Queue = jobs.ImportQueue
	_, err := a.river.Insert(ctx, args, opts)
	return err
}

func (a *APIv1) wakatimeImportWorker(ctx context.Context, job *river.Job[WakatimeImportArgs]) error {
	args := job.Args
	user, err := a.services.Users().GetUserById(args.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return river.JobCancel(err)
	}
	if err != nil {
		return err
	}
	if user.WakatimeApiKey == "" {
		return river.JobCancel(errors.New("WakaTime credentials are missing"))
	}
	if args.To.Before(args.From) {
		return nil
	}

	batch := make([]*models.Heartbeat, 0, 500)
	save := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := a.services.Heartbeat().InsertBatch(batch); err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}

	importer := imports.NewWakatimeImporter(user.WakatimeApiKey, args.ForceLegacy)
	err = importer.ImportInto(ctx, user, args.From, args.To, func(heartbeat *models.Heartbeat) error {
		batch = append(batch, heartbeat)
		if len(batch) == cap(batch) {
			return save()
		}
		return nil
	})
	return errors.Join(err, save())
}
