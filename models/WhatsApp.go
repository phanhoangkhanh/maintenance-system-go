package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ContractInfo struct {
	WhatsappID     string `json:"whatsapp_id"  form:"whatsapp_id"`
	PhoneJID      string `json:"phone_jid" form:"phone_jid"`
	PhoneNumber   string `json:"phone_number"  form:"phone_number"`
	FormattedNumber string `json:"formatted_number"  form:"formatted_number"`
	Name          string `json:"name"  form:"name"`
	PushName      string `json:"push_name"  form:"push_name"`
	ShortName     string `json:"short_name"  form:"short_name"`
	DisplayName   string `json:"display_name"  form:"display_name"`
}

type WhatsApp struct {
	ID         string `json:"id" gorm:"column:id;primaryKey" form:"id"`
	ChatID     string `json:"chat_id" gorm:"column:chat_id" form:"chat_id"`
	Sender     string `json:"sender" gorm:"column:sender" form:"sender"`
	Origin     ContractInfo `json:"origin" gorm:"serializer:json;type:jsonb;default:'{}';column:origin" form:"origin"`
	OriginID   string `json:"origin_id" gorm:"column:origin_id"`
	Peer       ContractInfo `json:"peer" gorm:"serializer:json;type:jsonb;default:'{}';column:peer" form:"peer"`
	PeerID     string `json:"peer_id" gorm:"column:peer_id"`
	IsGroup    bool   `json:"is_group" gorm:"column:is_group" form:"is_group"`

	Body      string     `json:"body" gorm:"column:body" form:"body"`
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
