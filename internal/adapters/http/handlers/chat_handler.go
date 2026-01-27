package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/chat"
	domainchat "github.com/sawaa/backend/internal/domain/chat"
	"github.com/sawaa/backend/internal/domain/common"
)

// ChatHandler handles chat-related HTTP requests
type ChatHandler struct {
	chatService *chat.Service
}

// NewChatHandler creates a new chat handler
func NewChatHandler(chatService *chat.Service) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// ListThreads handles listing chat threads
func (h *ChatHandler) ListThreads(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	var filter domainchat.ThreadFilter

	// Non-admin can only see their own threads
	if !usr.IsAdmin() {
		filter.UserID = &usr.ID
	}

	// Closed filter
	if closed := r.URL.Query().Get("closed"); closed != "" {
		c := closed == "true"
		filter.IsClosed = &c
	}

	result, err := h.chatService.ListThreads(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// GetThread handles getting a thread by ID
func (h *ChatHandler) GetThread(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	thread, err := h.chatService.GetThread(r.Context(), id, usr.ID, usr.IsAdmin())
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, thread)
}

// CreateThreadRequest represents create thread request
type CreateThreadRequest struct {
	OrderID *uuid.UUID `json:"order_id"`
	Subject string     `json:"subject"`
	Message string     `json:"message"`
}

// CreateThread handles creating a new thread
func (h *ChatHandler) CreateThread(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req CreateThreadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainchat.CreateThreadInput{
		OrderID: req.OrderID,
		Subject: req.Subject,
		Message: req.Message,
	}

	thread, err := h.chatService.CreateThread(r.Context(), usr.ID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, thread)
}

// ListMessages handles listing messages in a thread
func (h *ChatHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	messages, err := h.chatService.ListMessages(r.Context(), id, usr.ID, usr.IsAdmin(), pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(messages))
}

// SendMessageRequest represents send message request
type SendMessageRequest struct {
	Content string `json:"content"`
}

// SendMessage handles sending a message
func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	var req SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainchat.SendMessageInput{
		ThreadID: id,
		Content:  req.Content,
	}

	message, err := h.chatService.SendMessage(r.Context(), input, usr.ID, usr.IsAdmin())
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, message)
}

// MarkAsRead handles marking a thread as read
func (h *ChatHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	if err := h.chatService.MarkAsRead(r.Context(), id, usr.ID, usr.IsAdmin()); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}

// ListUnreadThreads handles listing unread threads (admin only)
func (h *ChatHandler) ListUnreadThreads(w http.ResponseWriter, r *http.Request) {
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	result, err := h.chatService.ListUnreadThreads(r.Context(), pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// CloseThread handles closing a thread (admin only)
func (h *ChatHandler) CloseThread(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	if err := h.chatService.CloseThread(r.Context(), id); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}

// ReopenThread handles reopening a thread (admin only)
func (h *ChatHandler) ReopenThread(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid thread ID")
		return
	}

	if err := h.chatService.ReopenThread(r.Context(), id); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}
