package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type InstanceStats struct {
	UserCount        uint
	SubjectCount     uint
	SubtopicCount    uint
	AssetCount       uint
	FlashcardCount   uint
	ChatCount        uint
	ChatMessageCount uint
	LogEvents        uint
}

func (c *DBConnector) GetStats() (*InstanceStats, error) {
	statsCtx, _ := context.WithDeadline(context.Background(), time.Now().Add(time.Second*time.Duration(3)))
	userCount, err := gorm.G[User](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	subjectCount, err := gorm.G[Subject](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	subtopicCount, err := gorm.G[Subtopic](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	assetCount, err := gorm.G[Asset](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	flashcardCount, err := gorm.G[Flashcard](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	chatCount, err := gorm.G[Chat](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	chatMessageCount, err := gorm.G[ChatMessage](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}
	logEvents, err := gorm.G[LogEvent](c.DB).Count(statsCtx, "id")
	if err != nil {
		return nil, err
	}

	return &InstanceStats{
		UserCount:        uint(userCount),
		SubjectCount:     uint(subjectCount),
		SubtopicCount:    uint(subtopicCount),
		AssetCount:       uint(assetCount),
		FlashcardCount:   uint(flashcardCount),
		ChatCount:        uint(chatCount),
		ChatMessageCount: uint(chatMessageCount),
		LogEvents:        uint(logEvents),
	}, nil
}
