package notifsvc

import (
	"context"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

type NotificationData struct {
	ID         int64  `json:"id"`
	ObjectType string `json:"objectType"`
	ObjectID   int64  `json:"objectId"`
	Action     string `json:"action"`
	Content    string `json:"content"`
	IsRead     bool   `json:"isRead"`
	CreatedAt  string `json:"createdAt"`
}

type NotificationService struct {
	store *postgres.Store
}

func NewNotificationService(store *postgres.Store) *NotificationService {
	return &NotificationService{store: store}
}

func (s *NotificationService) List(ctx context.Context, user *security.AuthenticatedUser, unreadOnly bool, limit, offset int32) ([]NotificationData, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListNotificationsForUser(ctx, postgres.ListNotificationsForUserParams{
		UserID:  user.Data.UserID,
		Column2: unreadOnly,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]NotificationData, 0, len(rows))
	for _, r := range rows {
		out = append(out, NotificationData{
			ID:         r.NotificationID,
			ObjectType: r.ObjectType,
			ObjectID:   r.ObjectIdentifier,
			Action:     r.Action,
			Content:    r.NotificationContent,
			IsRead:     r.IsRead,
			CreatedAt:  r.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, user *security.AuthenticatedUser) error {
	return s.store.Query.MarkAllNotificationsRead(ctx, user.Data.UserID)
}

func (s *NotificationService) Create(ctx context.Context, user *security.AuthenticatedUser, objectType string, objectID int64, action, content string, recipientIDs []int64) (*core.CommandProcessingResult, error) {
	if strings.TrimSpace(objectType) == "" || strings.TrimSpace(action) == "" || strings.TrimSpace(content) == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.notification.required", "objectType, action, and content are required.", "content"),
			},
		}
	}
	var notifID int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		id, err := q.CreateNotification(ctx, postgres.CreateNotificationParams{
			ObjectType:          strings.TrimSpace(objectType),
			ObjectIdentifier:    objectID,
			Action:              strings.TrimSpace(action),
			Actor:               pgtype.Int8{Int64: user.Data.UserID, Valid: user.Data.UserID > 0},
			IsSystemGenerated:   false,
			NotificationContent: strings.TrimSpace(content),
		})
		if err != nil {
			return err
		}
		notifID = id
		for _, uid := range recipientIDs {
			if uid <= 0 {
				continue
			}
			if err := q.MapNotificationToUser(ctx, postgres.MapNotificationToUserParams{
				NotificationID: id,
				UserID:         uid,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &notifID}, nil
}
