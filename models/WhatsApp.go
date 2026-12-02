package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WhatsApp struct {
	ID         string `json:"id" gorm:"column:id;primaryKey" form:"id"`
	ChatID     string `json:"chat_id" gorm:"column:chat_id" form:"chat_id"`
	Sender     string `json:"sender" gorm:"column:sender" form:"sender"`

	Body      string     `json:"body" gorm:"column:message_type" form:"body"`
	CreatedAt *time.Time `json:"created_at" gorm:"column:created_at" form:"created_at"` // CreatedAt is auto create current timestamp
	UpdatedAt *time.Time `json:"updated_at" gorm:"column:updated_at" form:"updated_at"` // UpdatedAt is auto update current timestamp
}

func (WhatsApp) TableName() string {
	return "whatsapp"
}

// Auto create ID
func (v *WhatsApp) BeforeCreate(tx *gorm.DB) (err error) {
	v.ID = uuid.New().String()
	return
}
