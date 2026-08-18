package voice

import (
	"context"
	"errors"
	"strings"
	"time"
)

type CallStatus string

const (
	CallQueued    CallStatus = "QUEUED"
	CallRinging   CallStatus = "RINGING"
	CallConnected CallStatus = "CONNECTED"
	CallCompleted CallStatus = "COMPLETED"
	CallFailed    CallStatus = "FAILED"
	CallCanceled  CallStatus = "CANCELED"
)

type CallRequest struct {
	UserID      string            `json:"userId"`
	PhoneNumber string            `json:"phoneNumber"`
	CampaignID  string            `json:"campaignId,omitempty"`
	Prompt      string            `json:"prompt,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type Call struct {
	CallID      string            `json:"callId" bson:"callId"`
	UserID      string            `json:"userId" bson:"userId"`
	PhoneNumber string            `json:"phoneNumber" bson:"phoneNumber"`
	CampaignID  string            `json:"campaignId,omitempty" bson:"campaignId,omitempty"`
	Prompt      string            `json:"prompt,omitempty" bson:"prompt,omitempty"`
	Status      CallStatus        `json:"status" bson:"status"`
	Provider    string            `json:"provider" bson:"provider"`
	Metadata    map[string]string `json:"metadata,omitempty" bson:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt" bson:"updatedAt"`
}

type Repository interface {
	Create(context.Context, Call) error
	Get(context.Context, string) (Call, error)
	Update(context.Context, Call) error
	Ping(context.Context) error
	Close(context.Context) error
}

type Provider interface {
	Name() string
	Start(context.Context, CallRequest) (Call, error)
	Cancel(context.Context, string) error
	Health(context.Context) error
	Close() error
}

var (
	ErrInvalidCall   = errors.New("invalid outbound call")
	ErrCallNotFound  = errors.New("outbound call not found")
	ErrCallDuplicate = errors.New("outbound call already exists")
)

func (r CallRequest) Validate() error {
	if strings.TrimSpace(r.UserID) == "" || strings.TrimSpace(r.PhoneNumber) == "" {
		return ErrInvalidCall
	}
	if len([]byte(r.Prompt)) > 256*1024 {
		return ErrInvalidCall
	}
	return nil
}
