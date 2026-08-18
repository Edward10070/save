package domain

import (
	"errors"
	"strings"
	"time"
)

// Alert is intentionally not an Incident. It has no ACK, owner, escalation,
// war-room, or Incident lifecycle semantics.
type AlertStatus string

const (
	AlertActive    AlertStatus = "ACTIVE"
	AlertRead      AlertStatus = "READ"
	AlertDismissed AlertStatus = "DISMISSED"
	AlertRecovered AlertStatus = "RECOVERED"
)

type AlertSeverity string

const (
	AlertInfo    AlertSeverity = "INFO"
	AlertNotice  AlertSeverity = "NOTICE"
	AlertWarning AlertSeverity = "WARNING"
)

type PersonalAlert struct {
	AlertID          string        `json:"alertId" bson:"alertId"`
	UserID           string        `json:"userId" bson:"userId"`
	RuleID           string        `json:"ruleId,omitempty" bson:"ruleId,omitempty"`
	RuleVersion      int64         `json:"ruleVersion,omitempty" bson:"ruleVersion,omitempty"`
	ScopeType        ScopeType     `json:"scopeType" bson:"scopeType"`
	ScopeID          string        `json:"scopeId" bson:"scopeId"`
	TitleKey         string        `json:"titleKey" bson:"titleKey"`
	Summary          string        `json:"summary,omitempty" bson:"summary,omitempty"`
	Severity         AlertSeverity `json:"severity" bson:"severity"`
	ObservedValue    float64       `json:"observedValue,omitempty" bson:"observedValue,omitempty"`
	Threshold        float64       `json:"threshold,omitempty" bson:"threshold,omitempty"`
	TriggeredAt      time.Time     `json:"triggeredAt" bson:"triggeredAt"`
	RecoveredAt      *time.Time    `json:"recoveredAt,omitempty" bson:"recoveredAt,omitempty"`
	Status           AlertStatus   `json:"status" bson:"status"`
	DeliveryChannels []string      `json:"deliveryChannels,omitempty" bson:"deliveryChannels,omitempty"`
	DedupFingerprint string        `json:"dedupFingerprint,omitempty" bson:"dedupFingerprint,omitempty"`
	Version          int64         `json:"version" bson:"version"`
	CreatedAt        time.Time     `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time     `json:"updatedAt" bson:"updatedAt"`
}

var ErrInvalidAlert = errors.New("invalid alert")

func (a PersonalAlert) Validate() error {
	if strings.TrimSpace(a.AlertID) == "" || strings.TrimSpace(a.UserID) == "" || strings.TrimSpace(a.TitleKey) == "" || a.ScopeType == "" || a.ScopeID == "" || !validAlertSeverity(a.Severity) || !validAlertStatus(a.Status) {
		return ErrInvalidAlert
	}
	return nil
}

func (a PersonalAlert) MarkRead() (PersonalAlert, bool) {
	if a.Status != AlertActive {
		return a, false
	}
	a.Status = AlertRead
	a.Version++
	a.UpdatedAt = time.Now().UTC()
	return a, true
}

func (a PersonalAlert) Dismiss() (PersonalAlert, bool) {
	if a.Status == AlertDismissed || a.Status == AlertRecovered {
		return a, false
	}
	a.Status = AlertDismissed
	a.Version++
	a.UpdatedAt = time.Now().UTC()
	return a, true
}

func (a PersonalAlert) Recover(now time.Time) (PersonalAlert, bool) {
	if a.Status == AlertRecovered {
		return a, false
	}
	a.Status = AlertRecovered
	a.RecoveredAt = &now
	a.Version++
	a.UpdatedAt = now
	return a, true
}

func validAlertSeverity(value AlertSeverity) bool {
	return value == AlertInfo || value == AlertNotice || value == AlertWarning
}

func validAlertStatus(value AlertStatus) bool {
	return value == AlertActive || value == AlertRead || value == AlertDismissed || value == AlertRecovered
}
