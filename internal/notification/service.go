package notification

import "context"

// repository is the persistence contract the service depends on.
type repository interface {
	Create(ctx context.Context, n Notification) (*Notification, error)
	Get(ctx context.Context, userID, id int64) (*Notification, error)
	List(ctx context.Context, userID int64, limit, offset int) ([]Notification, error)
	Update(ctx context.Context, userID, id int64, in UpdateInput) (*Notification, error)
	Delete(ctx context.Context, userID, id int64) error
}

// Service holds notification business logic and enforces per-user ownership.
type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID int64, in CreateInput) (*Notification, error) {
	status := in.Status
	if status == "" {
		status = StatusUnread
	}
	return s.repo.Create(ctx, Notification{Text: in.Text, Status: status, UserID: userID})
}

func (s *Service) Get(ctx context.Context, userID, id int64) (*Notification, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *Service) List(ctx context.Context, userID int64, limit, offset int) ([]Notification, error) {
	return s.repo.List(ctx, userID, limit, offset)
}

func (s *Service) Update(ctx context.Context, userID, id int64, in UpdateInput) (*Notification, error) {
	return s.repo.Update(ctx, userID, id, in)
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	return s.repo.Delete(ctx, userID, id)
}
