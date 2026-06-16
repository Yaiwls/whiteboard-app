package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/models"
)

// --- Comment methods ---

func (s *Service) CreateComment(ctx context.Context, userID, boardID string, req models.CreateCommentRequest) (*models.CommentDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}
	bid, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	if !s.canAccessBoard(ctx, userID, bid) {
		return nil, fmt.Errorf("access denied")
	}

	var parentID *uuid.UUID
	if req.ParentID != nil && *req.ParentID != "" {
		pid, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent ID")
		}
		parentID = &pid
	}

	comment := &models.BoardComment{
		ID:        uuid.New(),
		BoardID:   bid,
		ShapeID:   req.ShapeID,
		UserID:    uid,
		ParentID:  parentID,
		Content:   req.Content,
		Resolved:  false,
		PositionX: req.PositionX,
		PositionY: req.PositionY,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.BoardComment.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	user, _ := s.repo.User.GetByID(ctx, uid)
	userName := ""
	var userAvatar *string
	if user != nil {
		if user.DisplayName != nil {
			userName = *user.DisplayName
		} else {
			userName = user.Username
		}
		userAvatar = user.AvatarURL
	}

	return &models.CommentDTO{
		ID:         comment.ID,
		BoardID:    comment.BoardID,
		ShapeID:    comment.ShapeID,
		UserID:     comment.UserID,
		ParentID:   comment.ParentID,
		Content:    comment.Content,
		Resolved:   comment.Resolved,
		PositionX:  comment.PositionX,
		PositionY:  comment.PositionY,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
		UserName:   userName,
		UserAvatar: userAvatar,
	}, nil
}

func (s *Service) ListComments(ctx context.Context, userID, boardID string) ([]*models.CommentDTO, error) {
	bid, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	if !s.canAccessBoard(ctx, userID, bid) {
		return nil, fmt.Errorf("access denied")
	}

	comments, err := s.repo.BoardComment.ListByBoard(ctx, bid)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	dtos := make([]*models.CommentDTO, len(comments))
	for i, c := range comments {
		userName := ""
		var userAvatar *string
		if c.User != nil {
			if c.User.DisplayName != nil {
				userName = *c.User.DisplayName
			} else {
				userName = c.User.Username
			}
			userAvatar = c.User.AvatarURL
		}

		dtos[i] = &models.CommentDTO{
			ID:         c.ID,
			BoardID:    c.BoardID,
			ShapeID:    c.ShapeID,
			UserID:     c.UserID,
			ParentID:   c.ParentID,
			Content:    c.Content,
			Resolved:   c.Resolved,
			PositionX:  c.PositionX,
			PositionY:  c.PositionY,
			CreatedAt:  c.CreatedAt,
			UpdatedAt:  c.UpdatedAt,
			UserName:   userName,
			UserAvatar: userAvatar,
		}
	}
	return dtos, nil
}

func (s *Service) UpdateComment(ctx context.Context, userID, commentID string, req models.UpdateCommentRequest) (*models.CommentDTO, error) {
	cid, err := uuid.Parse(commentID)
	if err != nil {
		return nil, fmt.Errorf("invalid comment ID")
	}

	comment, err := s.repo.BoardComment.GetByID(ctx, cid)
	if err != nil {
		return nil, fmt.Errorf("comment not found")
	}

	if comment.UserID.String() != userID {
		return nil, fmt.Errorf("only the author can update this comment")
	}

	if req.Content != nil {
		comment.Content = *req.Content
	}
	if req.Resolved != nil {
		comment.Resolved = *req.Resolved
	}
	comment.UpdatedAt = time.Now()

	if err := s.repo.BoardComment.Update(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	userName := ""
	var userAvatar *string
	user, _ := s.repo.User.GetByID(ctx, comment.UserID)
	if user != nil {
		if user.DisplayName != nil {
			userName = *user.DisplayName
		} else {
			userName = user.Username
		}
		userAvatar = user.AvatarURL
	}

	return &models.CommentDTO{
		ID:         comment.ID,
		BoardID:    comment.BoardID,
		ShapeID:    comment.ShapeID,
		UserID:     comment.UserID,
		ParentID:   comment.ParentID,
		Content:    comment.Content,
		Resolved:   comment.Resolved,
		PositionX:  comment.PositionX,
		PositionY:  comment.PositionY,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
		UserName:   userName,
		UserAvatar: userAvatar,
	}, nil
}

func (s *Service) DeleteComment(ctx context.Context, userID, commentID string) error {
	cid, err := uuid.Parse(commentID)
	if err != nil {
		return fmt.Errorf("invalid comment ID")
	}

	comment, err := s.repo.BoardComment.GetByID(ctx, cid)
	if err != nil {
		return fmt.Errorf("comment not found")
	}

	if comment.UserID.String() != userID {
		return fmt.Errorf("only the author can delete this comment")
	}

	return s.repo.BoardComment.Delete(ctx, cid)
}

// --- Chat methods ---

func (s *Service) CreateChatMessage(ctx context.Context, userID, boardID string, req models.CreateChatMessageRequest) (*models.ChatMessageDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}
	bid, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	if !s.canAccessBoard(ctx, userID, bid) {
		return nil, fmt.Errorf("access denied")
	}

	msg := &models.ChatMessage{
		ID:        uuid.New(),
		BoardID:   bid,
		UserID:    uid,
		Content:   req.Content,
		CreatedAt: time.Now(),
	}

	if err := s.repo.ChatMessage.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to create chat message: %w", err)
	}

	user, _ := s.repo.User.GetByID(ctx, uid)
	userName := ""
	var userAvatar *string
	if user != nil {
		if user.DisplayName != nil {
			userName = *user.DisplayName
		} else {
			userName = user.Username
		}
		userAvatar = user.AvatarURL
	}

	return &models.ChatMessageDTO{
		ID:         msg.ID,
		BoardID:    msg.BoardID,
		UserID:     msg.UserID,
		UserName:   userName,
		UserAvatar: userAvatar,
		Content:    msg.Content,
		CreatedAt:  msg.CreatedAt,
	}, nil
}

func (s *Service) ListChatMessages(ctx context.Context, userID, boardID string, limit, offset int) ([]*models.ChatMessageDTO, error) {
	bid, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	if !s.canAccessBoard(ctx, userID, bid) {
		return nil, fmt.Errorf("access denied")
	}

	messages, err := s.repo.ChatMessage.ListByBoard(ctx, bid, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list chat messages: %w", err)
	}

	dtos := make([]*models.ChatMessageDTO, len(messages))
	for i, m := range messages {
		userName := ""
		var userAvatar *string
		if m.User != nil {
			if m.User.DisplayName != nil {
				userName = *m.User.DisplayName
			} else {
				userName = m.User.Username
			}
			userAvatar = m.User.AvatarURL
		}

		dtos[i] = &models.ChatMessageDTO{
			ID:         m.ID,
			BoardID:    m.BoardID,
			UserID:     m.UserID,
			UserName:   userName,
			UserAvatar: userAvatar,
			Content:    m.Content,
			CreatedAt:  m.CreatedAt,
		}
	}
	return dtos, nil
}

// --- Notification methods ---

func (s *Service) CreateNotification(ctx context.Context, req models.CreateNotificationRequest) error {
	var body *string
	if req.Body != "" {
		body = &req.Body
	}
	var link *string
	if req.Link != "" {
		link = &req.Link
	}

	notification := &models.Notification{
		ID:        uuid.New(),
		UserID:    req.UserID,
		Type:      req.Type,
		Title:     req.Title,
		Body:      body,
		Link:      link,
		Read:      false,
		CreatedAt: time.Now(),
	}

	return s.repo.Notification.Create(ctx, notification)
}

func (s *Service) ListNotifications(ctx context.Context, userID string, limit, offset int) ([]*models.NotificationDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	notifications, err := s.repo.Notification.ListByUser(ctx, uid, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list notifications: %w", err)
	}

	dtos := make([]*models.NotificationDTO, len(notifications))
	for i, n := range notifications {
		dtos[i] = &models.NotificationDTO{
			ID:        n.ID,
			Type:      n.Type,
			Title:     n.Title,
			Body:      n.Body,
			Link:      n.Link,
			Read:      n.Read,
			CreatedAt: n.CreatedAt,
		}
	}
	return dtos, nil
}

func (s *Service) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return 0, fmt.Errorf("invalid user ID")
	}
	return s.repo.Notification.GetUnreadCount(ctx, uid)
}

func (s *Service) MarkNotificationRead(ctx context.Context, userID, notificationID string) error {
	nid, err := uuid.Parse(notificationID)
	if err != nil {
		return fmt.Errorf("invalid notification ID")
	}
	return s.repo.Notification.MarkRead(ctx, nid)
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context, userID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}
	return s.repo.Notification.MarkAllRead(ctx, uid)
}
