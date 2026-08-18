package im

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type HTTPHandler struct{ service *Service }

func NewHTTPHandler(service *Service) *HTTPHandler { return &HTTPHandler{service: service} }

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/im/conversations", h.listConversations)
	mux.HandleFunc("GET /api/v1/im/conversations/updates", h.listConversationUpdates)
	mux.HandleFunc("POST /api/v1/im/conversations", h.createConversation)
	mux.HandleFunc("GET /api/v1/im/conversations/{conversationId}/messages", h.listMessages)
	mux.HandleFunc("POST /api/v1/im/conversations/{conversationId}/messages", h.sendMessage)
	mux.HandleFunc("POST /api/v1/im/conversations/{conversationId}/messages/{messageId}/retract", h.retractMessage)
	mux.HandleFunc("POST /api/v1/im/conversations/{conversationId}/read", h.markRead)
	mux.HandleFunc("GET /api/v1/im/conversations/{conversationId}/read", h.getReadCursor)
	mux.HandleFunc("GET /api/v1/im/conversations/{conversationId}/peer-read", h.getPeerReadCursor)
	mux.HandleFunc("POST /api/v1/im/system-notices", h.sendSystemNotice)
	mux.HandleFunc("GET /api/v1/im/groups", h.listGroups)
	mux.HandleFunc("POST /api/v1/im/groups", h.createGroup)
	mux.HandleFunc("GET /api/v1/im/groups/{groupId}", h.getGroup)
	mux.HandleFunc("PATCH /api/v1/im/groups/{groupId}", h.updateGroup)
	mux.HandleFunc("POST /api/v1/im/groups/{groupId}/members", h.addGroupMembers)
	mux.HandleFunc("DELETE /api/v1/im/groups/{groupId}/members/{userId}", h.removeGroupMember)
	mux.HandleFunc("POST /api/v1/im/groups/{groupId}/leave", h.leaveGroup)
	mux.HandleFunc("POST /api/v1/im/groups/{groupId}/conversation", h.getGroupConversation)
}

type conversationRequest struct {
	RecipientUserID string `json:"recipientUserId"`
}
type messageRequest struct {
	RecipientUserID  string           `json:"recipientUserId"`
	ClientMessageID  string           `json:"clientMessageId"`
	Type             MessageType      `json:"type"`
	Category         MessageCategory  `json:"category"`
	Body             string           `json:"body"`
	Content          MessageContent   `json:"content"`
	Mentions         []MessageMention `json:"mentions"`
	ReplyToMessageID string           `json:"replyToMessageId"`
}
type readRequest struct {
	Sequence int64 `json:"sequence"`
}

type createGroupRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	MemberIDs   []string `json:"memberIds"`
}
type updateGroupRequest struct {
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	Announcement *string `json:"announcement"`
	AvatarURL    *string `json:"avatarUrl"`
}
type groupMembersRequest struct {
	UserIDs []string `json:"userIds"`
}

func (h *HTTPHandler) listConversations(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		h.writeError(w, err)
		return
	}
	page, err := h.service.ListConversations(r.Context(), actorID, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) listConversationUpdates(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		h.writeError(w, err)
		return
	}
	page, err := h.service.ListConversationUpdates(r.Context(), actorID, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) createConversation(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request conversationRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	conversation, err := h.service.GetOrCreateConversation(r.Context(), actorID, request.RecipientUserID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, conversation)
}

func (h *HTTPHandler) listMessages(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	before, err := queryInt64(r, "beforeSeq")
	if err != nil {
		h.writeError(w, err)
		return
	}
	after, err := queryInt64(r, "afterSeq")
	if err != nil {
		h.writeError(w, err)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		h.writeError(w, err)
		return
	}
	page, err := h.service.ListMessages(r.Context(), actorID, r.PathValue("conversationId"), before, after, limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) sendMessage(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request messageRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.Type == "" {
		request.Type = MessageText
	}
	message, err := h.service.SendMessage(r.Context(), SendMessageInput{ConversationID: r.PathValue("conversationId"), SenderUserID: actorID, RecipientUserID: request.RecipientUserID, ClientMessageID: request.ClientMessageID, Type: request.Type, Category: request.Category, Body: request.Body, Content: request.Content, Mentions: request.Mentions, ReplyToMessageID: request.ReplyToMessageID})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, message)
}

func (h *HTTPHandler) sendSystemNotice(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request messageRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	typeValue := request.Type
	if typeValue == "" {
		typeValue = MessageSystemNotice
	}
	message, err := h.service.SendMessage(r.Context(), SendMessageInput{SenderUserID: actorID, RecipientUserID: request.RecipientUserID, ClientMessageID: request.ClientMessageID, Type: typeValue, Category: MessageCategoryNotification, Body: request.Body, Content: request.Content, Mentions: request.Mentions, ReplyToMessageID: request.ReplyToMessageID})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, message)
}

func (h *HTTPHandler) listGroups(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		h.writeError(w, err)
		return
	}
	page, err := h.service.ListGroups(r.Context(), actorID, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) createGroup(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request createGroupRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.CreateGroup(r.Context(), actorID, CreateGroupInput{Name: request.Name, Description: request.Description, MemberIDs: request.MemberIDs})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, value)
}

func (h *HTTPHandler) getGroup(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.GetGroup(r.Context(), actorID, r.PathValue("groupId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) updateGroup(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request updateGroupRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.UpdateGroup(r.Context(), actorID, UpdateGroupInput{GroupID: r.PathValue("groupId"), Name: request.Name, Description: request.Description, Announcement: request.Announcement, AvatarURL: request.AvatarURL})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) addGroupMembers(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request groupMembersRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.AddGroupMembers(r.Context(), actorID, r.PathValue("groupId"), request.UserIDs)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) removeGroupMember(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.RemoveGroupMember(r.Context(), actorID, r.PathValue("groupId"), r.PathValue("userId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) leaveGroup(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.RemoveGroupMember(r.Context(), actorID, r.PathValue("groupId"), actorID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) getGroupConversation(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.GetGroupConversation(r.Context(), actorID, r.PathValue("groupId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) retractMessage(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	message, err := h.service.RetractMessage(r.Context(), actorID, r.PathValue("conversationId"), r.PathValue("messageId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, message)
}

func (h *HTTPHandler) markRead(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	var request readRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.MarkRead(r.Context(), actorID, r.PathValue("conversationId"), request.Sequence)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) getReadCursor(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.GetReadCursor(r.Context(), actorID, r.PathValue("conversationId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) getPeerReadCursor(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actorContext(w, r)
	if !ok {
		return
	}
	value, err := h.service.GetPeerReadCursor(r.Context(), actorID, r.PathValue("conversationId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func actorContext(w http.ResponseWriter, r *http.Request) (string, bool) {
	actorID := strings.TrimSpace(r.Header.Get("X-Actor-User-ID"))
	if actorID == "" {
		httpapi.JSONError(w, http.StatusUnauthorized, "actor_required", "X-Actor-User-ID is required")
		return "", false
	}
	return actorID, true
}

func queryInt(r *http.Request, name string) (int, error) {
	value := strings.TrimSpace(r.URL.Query().Get(name))
	if value == "" {
		return 0, nil
	}
	result, err := strconv.Atoi(value)
	if err != nil || result < 0 {
		return 0, ErrInvalidMessage
	}
	return result, nil
}

func queryInt64(r *http.Request, name string) (int64, error) {
	value := strings.TrimSpace(r.URL.Query().Get(name))
	if value == "" {
		return 0, nil
	}
	result, err := strconv.ParseInt(value, 10, 64)
	if err != nil || result < 0 {
		return 0, ErrInvalidMessage
	}
	return result, nil
}

func (h *HTTPHandler) writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrConversationNotFound), errors.Is(err, ErrMessageNotFound), errors.Is(err, ErrGroupNotFound), errors.Is(err, user.ErrUserNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrInvalidConversation), errors.Is(err, ErrInvalidMessage), errors.Is(err, ErrInvalidGroup), errors.Is(err, ErrGroupOwnerRequired), errors.Is(err, ErrMessageTooLarge):
		status = http.StatusBadRequest
	case errors.Is(err, user.ErrPermissionDenied), errors.Is(err, user.ErrUserDisabled), errors.Is(err, ErrConversationAccess), errors.Is(err, ErrGroupAccess):
		status = http.StatusForbidden
	case errors.Is(err, ErrDuplicateMessage):
		status = http.StatusConflict
	}
	httpapi.JSONError(w, status, "im_service_error", err.Error())
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return false
	}
	return true
}
