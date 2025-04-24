package models

import (
	"time"
)

type Conversation struct {
	Model
	UserID        uint      `json:"user_id" gorm:"index"`
	Title         string    `json:"title"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	ModelName     string    `json:"model" gorm:"column:model"`
	Agent         string    `json:"agent"`
	WorkspacePath string    `json:"workspace_path"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Conversation) TableName() string {
	return "app_conversation"
}

type ConversationEvent struct {
	Model
	ConversationID string    `json:"conversation_id" gorm:"index"`
	EventID        string    `json:"event_id" gorm:"index"`
	EventType      string    `json:"event_type"`
	Source         string    `json:"source"`
	Content        string    `json:"content" gorm:"type:text"`
	Timestamp      time.Time `json:"timestamp"`
	CreatedAt      time.Time `json:"created_at"`
}

func (ConversationEvent) TableName() string {
	return "app_conversationevent"
}

type UserSettings struct {
	Model
	UserID    uint                   `json:"user_id" gorm:"index;not null"`
	Settings  map[string]interface{} `json:"settings" gorm:"type:jsonb"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

func (UserSettings) TableName() string {
	return "app_usersettings"
}

type GitHubToken struct {
	Model
	UserID       uint      `json:"user_id" gorm:"index;not null"`
	AccessToken  string    `json:"access_token" gorm:"type:text"`
	RefreshToken string    `json:"refresh_token" gorm:"type:text"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (GitHubToken) TableName() string {
	return "app_githubtoken"
}

type GiteeToken struct {
	Model
	UserID       uint      `json:"user_id" gorm:"index;not null"`
	AccessToken  string    `json:"access_token" gorm:"type:text"`
	RefreshToken string    `json:"refresh_token" gorm:"type:text"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (GiteeToken) TableName() string {
	return "app_giteetoken"
}

type UserCredits struct {
	Model
	UserID    uint      `json:"user_id" gorm:"index;not null;unique"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserCredits) TableName() string {
	return "app_usercredits"
}

type CreditTransaction struct {
	Model
	UserID          uint      `json:"user_id" gorm:"index;not null"`
	Amount          float64   `json:"amount"`
	TransactionType string    `json:"transaction_type"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CreditTransaction) TableName() string {
	return "app_credittransaction"
}

type PolarSubscription struct {
	Model
	UserID             uint      `json:"user_id" gorm:"index;not null"`
	SubscriptionID     string    `json:"subscription_id" gorm:"unique"`
	PlanID             string    `json:"plan_id"`
	Status             string    `json:"status"`
	CurrentPeriodStart time.Time `json:"current_period_start"`
	CurrentPeriodEnd   time.Time `json:"current_period_end"`
	CancelAtPeriodEnd  bool      `json:"cancel_at_period_end"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (PolarSubscription) TableName() string {
	return "app_polarsubscription"
}
