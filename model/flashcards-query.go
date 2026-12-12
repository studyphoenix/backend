package model

import (
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type FlashcardQuery struct {
	Name               *string `form:"q" binding:"omitempty,printascii"`
	ExactMatch         *bool   `form:"exactMatch" binding:"omitempty,boolean"`
	Offset             *uint   `form:"offset" binding:"omitempty,min=0,max=50"` // OFFSET
	Limit              *uint   `form:"count" binding:"omitempty,min=5,max=100"`  // LIMIT
	SubtopicID         *uint   `form:"subtopicId" binding:"omitempty,min=0"`
	Subtopics          *string `form:"subtopics" binding:"omitempty"`
	MinCompletionCount *uint   `form:"minCompletionCount" binding:"omitempty,numeric,min=0"`
	MaxCompletionCount *uint   `form:"maxCompletionCount" binding:"omitempty,numeric,min=0"`
}

func (c *DBConnector) QueryFlashcards(query FlashcardQuery, uid uint) ([]Flashcard, error) {
	sql := gorm.G[Flashcard](c.DB).Where("user_id = ?", uid)

	// Name
	if query.Name != nil {
		if query.ExactMatch != nil && !*query.ExactMatch {
			sql = sql.Where("name = ?", *query.Name)
		} else {
			sql = sql.Where("name LIKE ?", "%"+*query.Name+"%")
		}
	}

	// CompletionCount
	if query.MaxCompletionCount != nil {
		sql = sql.Where("completion_count < ?", *query.MaxCompletionCount+1)
	}

	if query.MinCompletionCount != nil {
		sql = sql.Where("completion_count > ?", *query.MinCompletionCount-1)
	}

	// SubtopicID
	if query.SubtopicID != nil {
		sq := c.DB.Select("flashcard_id").Where("subtopic_id = ?", *query.SubtopicID).Table("subtopics_flashcards")
		sql = sql.Where("id IN (?)", sq)
	}

	// Multiple subtopics
	if query.Subtopics != nil {
		strs := strings.Split(*query.Subtopics, "-")
		ids := []uint{}
		for _, str := range strs {
			val, err := strconv.ParseUint(str, 10, 32)
			if err != nil {
				return nil, err
			}
			ids = append(ids, uint(val))
		}
		sq := c.DB.Select("flashcard_id").Where("subtopic_id IN ?", ids).Table("subtopics_flashcards")
		sql = sql.Where("id IN (?)", sq)
	}

	// Offset
	if query.Offset != nil {
		offset := int(*query.Offset)
		if offset < 0 {
			return nil, errors.New("invalid offset specified")
		}
		sql = sql.Offset(offset)
	}

	// Limit
	limit := 25
	if query.Limit != nil {
		limit = int(*query.Limit)
	}

	if limit < 5 || limit > 100 {
		limit = 25
	}

	return sql.Limit(limit).Find(ctx)
}
