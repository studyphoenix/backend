package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/TwiN/logr"
	"gorm.io/gorm"
)

func (c *DBConnector) GetChatMessage(id uint) (ChatMessage, error) {
	return gorm.G[ChatMessage](c.DB).Where("id = ?", id).First(ctx)
}

func (c *DBConnector) ClearChatMessages(id uint, uid uint) error {
	_, err := c.GetChat(id, uid)
	if err != nil {
		return err
	}

	rows, err := gorm.G[ChatMessage](c.DB).Where("chat_id = ?", id).Delete(ctx)
	if err != nil {
		return errors.New("ERR_NO_ROWS")
	} else if rows == 0 {
		return err
	}

	return nil
}

func (c *DBConnector) UpdateChatMessage(id uint, req UpdateChatMessageRequest, uid uint) bool {
	msg, err := c.GetChatMessage(id)
	if err != nil {
		return false
	}

	_, err = c.GetChat(msg.ChatID, uid)
	if err != nil {
		return false
	}

	msg.ModelMessage = dereferenceOrDefault(req.ModelMessage, msg.ModelMessage)
	msg.UserMessage = dereferenceOrDefault(req.UserMessage, msg.UserMessage)
	msg.Summary = dereferenceOrDefault(req.Summary, msg.Summary)
	msg.UpdatedAt = time.Now()

	if c.DB.Save(&msg).Error != nil {
		return false
	}
	return true
}

func (c *DBConnector) CreateChatMessage(req AddChatMessageRequest, chatid uint, uid uint) (uint, bool) {
	_, err := c.GetChat(chatid, uid)
	if err != nil {
		logr.Debugf("Could not find chat to create message: %v", err)
		return 0, false
	}
	msg := ChatMessage{
		UpdatedAt:    time.Now(),
		ChatID:       chatid,
		UserMessage:  req.UserMessage,
		ModelMessage: req.ModelMessage,
		Summary:      req.Summary,
	}

	result := gorm.WithResult()
	err = gorm.G[ChatMessage](c.DB, result).Create(ctx, &msg)
	if err != nil {
		logr.Debug(fmt.Sprintf("Failed to update DB to create message: %v", err))
		return 0, false
	}
	return msg.ID, true
}

func (c *DBConnector) DeleteChatMessage(id uint, uid uint) bool {
	msg, err := c.GetChatMessage(id)
	if err != nil {
		return false
	}

	_, err = c.GetChat(msg.ChatID, uid)
	if err != nil {
		return false
	}

	if rows, err := gorm.G[ChatMessage](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
		return false
	}
	return true
}
