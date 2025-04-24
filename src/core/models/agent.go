package models

import (
	"time"
)

type AgentConfiguration struct {
	Model
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Type          string                 `json:"type"`
	Configuration map[string]interface{} `json:"configuration" gorm:"type:jsonb"`
	IsActive      bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

func (AgentConfiguration) TableName() string {
	return "agent_agentconfiguration"
}

type RuntimeConfiguration struct {
	Model
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Configuration map[string]interface{} `json:"configuration" gorm:"type:jsonb"`
	IsActive      bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

func (RuntimeConfiguration) TableName() string {
	return "agent_runtimeconfiguration"
}

type AgentRun struct {
	Model
	UserID              uint      `json:"user_id" gorm:"index"`
	AgentConfigurationID uint      `json:"agent_configuration_id" gorm:"index"`
	RuntimeConfigurationID uint    `json:"runtime_configuration_id" gorm:"index"`
	Status              string    `json:"status"`
	StartTime           time.Time `json:"start_time"`
	EndTime             time.Time `json:"end_time"`
	Result              string    `json:"result" gorm:"type:text"`
	Error               string    `json:"error" gorm:"type:text"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (AgentRun) TableName() string {
	return "agent_agentrun"
}

type Trajectory struct {
	Model
	UserID      uint                   `json:"user_id" gorm:"index"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Data        map[string]interface{} `json:"data" gorm:"type:jsonb"`
	IsPublic    bool                   `json:"is_public" gorm:"default:false"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (Trajectory) TableName() string {
	return "agent_trajectory"
}

type TrajectoryStep struct {
	Model
	TrajectoryID uint                   `json:"trajectory_id" gorm:"index"`
	StepNumber   int                    `json:"step_number"`
	StepType     string                 `json:"step_type"`
	Data         map[string]interface{} `json:"data" gorm:"type:jsonb"`
	CreatedAt    time.Time              `json:"created_at"`
}

func (TrajectoryStep) TableName() string {
	return "agent_trajectorystep"
}

type AgentTool struct {
	Model
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Configuration map[string]interface{} `json:"configuration" gorm:"type:jsonb"`
	IsActive    bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (AgentTool) TableName() string {
	return "agent_agenttool"
}

type AgentModule struct {
	Model
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Configuration map[string]interface{} `json:"configuration" gorm:"type:jsonb"`
	IsActive    bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (AgentModule) TableName() string {
	return "agent_agentmodule"
}
