package service

import (
	"context"
	"device-param-hub/internal/model"
	"device-param-hub/internal/websocket"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParamService struct {
	db        *gorm.DB
	wsManager *websocket.Manager
}

func NewParamService(db *gorm.DB, wsManager *websocket.Manager) *ParamService {
	return &ParamService{
		db:        db,
		wsManager: wsManager,
	}
}

func (s *ParamService) ListParams(deviceID string) ([]model.Param, error) {
	var params []model.Param
	query := s.db
	if deviceID != "" {
		query = query.Where("device_id = ?", deviceID)
	}
	err := query.Order("updated_at DESC").Find(&params).Error
	return params, err
}

func (s *ParamService) CreateParam(param *model.Param) error {
	// 检查是否已存在
	var existing model.Param
	err := s.db.Where("device_id = ? AND name = ?", param.DeviceID, param.Name).First(&existing).Error
	if err == nil {
		// 更新
		existing.Value = param.Value
		existing.Label = param.Label
		existing.ValueType = param.ValueType
		return s.db.Save(&existing).Error
	}
	return s.db.Create(param).Error
}

func (s *ParamService) SendParams(deviceID string, paramNames []string) error {
	conn := s.wsManager.GetDevice(deviceID)
	if conn == nil {
		return errors.New("device offline")
	}

	var params []model.Param
	err := s.db.Where("device_id = ? AND name IN ?", deviceID, paramNames).Find(&params).Error
	if err != nil {
		return fmt.Errorf("query params: %w", err)
	}
	if len(params) == 0 {
		return errors.New("no params found")
	}

	msgID := uuid.New().String()

	err = s.db.Transaction(func(tx *gorm.DB) error {
		for i := range params {
			params[i].UpdatedAt = time.Now()
			if err := tx.Save(&params[i]).Error; err != nil {
				return err
			}
		}

		payload, _ := json.Marshal(map[string]interface{}{
			"params": params,
		})
		msg := websocket.Message{
			ID:      msgID,
			Type:    "param_update",
			Payload: payload,
		}

		if err := conn.Send(msg); err != nil {
			return fmt.Errorf("send ws message: %w", err)
		}

		log.Printf("[Service] param sent to device=%s msgId=%s params=%d", deviceID, msgID, len(params))

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resultCh := make(chan websocket.ConfirmResult, 1)
		s.wsManager.StoreConfirmChan(msgID, resultCh)
		defer s.wsManager.DeleteConfirmChan(msgID)

		select {
		case result := <-resultCh:
			if result.Code != 0 {
				s.logSend(tx, deviceID, msgID, "rejected", result.Error)
				return fmt.Errorf("device rejected: %s", result.Error)
			}
			s.logSend(tx, deviceID, msgID, "success", "")
			log.Printf("[Service] param confirmed device=%s msgId=%s", deviceID, msgID)
			return nil
		case <-ctx.Done():
			s.logSend(tx, deviceID, msgID, "timeout", "confirm timeout")
			return errors.New("device confirm timeout (5s)")
		}
	})

	return err
}

func (s *ParamService) logSend(tx *gorm.DB, deviceID, msgID, status, detail string) {
	sendLog := model.SendLog{
		DeviceID: deviceID,
		MsgID:    msgID,
		Status:   status,
		Detail:   detail,
	}
	tx.Create(&sendLog)
}
