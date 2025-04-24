package models

import (
	"time"
)

type MLModel struct {
	Model
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Version     string                 `json:"version"`
	Parameters  map[string]interface{} `json:"parameters" gorm:"type:jsonb"`
	Metrics     map[string]interface{} `json:"metrics" gorm:"type:jsonb"`
	IsActive    bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (MLModel) TableName() string {
	return "ml_mlmodel"
}

type MLModelVersion struct {
	Model
	MLModelID   uint                   `json:"ml_model_id" gorm:"index"`
	Version     string                 `json:"version"`
	Parameters  map[string]interface{} `json:"parameters" gorm:"type:jsonb"`
	Metrics     map[string]interface{} `json:"metrics" gorm:"type:jsonb"`
	IsActive    bool                   `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (MLModelVersion) TableName() string {
	return "ml_mlmodelversion"
}

type MLInference struct {
	Model
	MLModelID   uint                   `json:"ml_model_id" gorm:"index"`
	Input       map[string]interface{} `json:"input" gorm:"type:jsonb"`
	Output      map[string]interface{} `json:"output" gorm:"type:jsonb"`
	Latency     float64                `json:"latency"`
	CreatedAt   time.Time              `json:"created_at"`
}

func (MLInference) TableName() string {
	return "ml_mlinference"
}

type MLBenchmark struct {
	Model
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters" gorm:"type:jsonb"`
	Results     map[string]interface{} `json:"results" gorm:"type:jsonb"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (MLBenchmark) TableName() string {
	return "ml_mlbenchmark"
}

type MLBenchmarkRun struct {
	Model
	MLBenchmarkID uint                   `json:"ml_benchmark_id" gorm:"index"`
	MLModelID     uint                   `json:"ml_model_id" gorm:"index"`
	Parameters    map[string]interface{} `json:"parameters" gorm:"type:jsonb"`
	Results       map[string]interface{} `json:"results" gorm:"type:jsonb"`
	StartTime     time.Time              `json:"start_time"`
	EndTime       time.Time              `json:"end_time"`
	Status        string                 `json:"status"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

func (MLBenchmarkRun) TableName() string {
	return "ml_mlbenchmarkrun"
}

type MLDataset struct {
	Model
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Metadata    map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
	FilePath    string                 `json:"file_path"`
	Size        int64                  `json:"size"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func (MLDataset) TableName() string {
	return "ml_mldataset"
}

type MLFineTuningJob struct {
	Model
	MLModelID     uint                   `json:"ml_model_id" gorm:"index"`
	TrainingDatasetID uint               `json:"training_dataset_id" gorm:"index"`
	ValidationDatasetID uint             `json:"validation_dataset_id" gorm:"index"`
	Parameters    map[string]interface{} `json:"parameters" gorm:"type:jsonb"`
	Results       map[string]interface{} `json:"results" gorm:"type:jsonb"`
	Status        string                 `json:"status"`
	StartTime     time.Time              `json:"start_time"`
	EndTime       time.Time              `json:"end_time"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

func (MLFineTuningJob) TableName() string {
	return "ml_mlfinetuningjob"
}
