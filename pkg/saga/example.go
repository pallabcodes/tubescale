package saga

import "context"

// Example: Video Upload Saga
// This demonstrates how to use the saga pattern for a distributed transaction
// involving multiple services: Upload → Metadata → Transcode

// VideoUploadData holds data for the video upload saga
type VideoUploadData struct {
	VideoID    uint
	UserID     uint
	ObjectKey  string
	Title      string
	MetadataID uint // Populated by metadata step
	JobID      string // Populated by transcode step
}

// NewVideoUploadSaga creates a saga for video upload
func NewVideoUploadSaga(
	createMetadata func(ctx context.Context, data *VideoUploadData) error,
	deleteMetadata func(ctx context.Context, data *VideoUploadData) error,
	startTranscode func(ctx context.Context, data *VideoUploadData) error,
	cancelTranscode func(ctx context.Context, data *VideoUploadData) error,
	notifyUser func(ctx context.Context, data *VideoUploadData) error,
) *Saga {
	return New("video-upload").
		AddStep(Step{
			Name: "create-metadata",
			Execute: func(ctx context.Context, d interface{}) error {
				return createMetadata(ctx, d.(*VideoUploadData))
			},
			Compensate: func(ctx context.Context, d interface{}) error {
				return deleteMetadata(ctx, d.(*VideoUploadData))
			},
		}).
		AddStep(Step{
			Name: "start-transcode",
			Execute: func(ctx context.Context, d interface{}) error {
				return startTranscode(ctx, d.(*VideoUploadData))
			},
			Compensate: func(ctx context.Context, d interface{}) error {
				return cancelTranscode(ctx, d.(*VideoUploadData))
			},
		}).
		AddStep(Step{
			Name: "notify-user",
			Execute: func(ctx context.Context, d interface{}) error {
				return notifyUser(ctx, d.(*VideoUploadData))
			},
			Compensate: nil, // No compensation needed
		})
}

// Usage example (pseudo-code):
// saga := NewVideoUploadSaga(metadataSvc.Create, metadataSvc.Delete, ...)
// err := saga.Execute(ctx, &VideoUploadData{...})
