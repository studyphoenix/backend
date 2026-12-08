package model

import (
	"maps"
	"time"

	"github.com/TwiN/logr"
	"gorm.io/gorm"
)

func (c *DBConnector) GetFlashcard(id uint, uid uint) (Flashcard, error) {
	return gorm.G[Flashcard](c.DB).Where("id = ? AND user_id = ?", id, uid).First(ctx)
}

func (c *DBConnector) UpdateFlashcard(id uint, req UpdateFlashcardRequest, uid uint) bool {
	flashcard, err := c.GetFlashcard(id, uid)
	if err != nil {
		return false
	}

	flashcard.Content = dereferenceOrDefault(req.Content, flashcard.Content)
	flashcard.Name = dereferenceOrDefault(req.Name, flashcard.Name)
	flashcard.Score = dereferenceOrDefault(req.Score, flashcard.Score)
	flashcard.UpdatedAt = time.Now()

	if c.DB.Save(&flashcard).Error != nil {
		return false
	}
	return true
}

func (c *DBConnector) CreateFlashcard(req CreateFlashcardRequest, userid uint) (uint, bool) {
	flashcard := Flashcard{
		Name:      req.Name,
		Content:   req.Content,
		UserID:    userid,
		UpdatedAt: time.Now(),
		Score:     1,
	}

	result := gorm.WithResult()
	err := gorm.G[Flashcard](c.DB, result).Create(ctx, &flashcard)
	if err != nil {
		return 0, false
	}
	return flashcard.ID, true
}

func (c *DBConnector) BulkCreateFlashcard(req []CreateFlashcardRequest, userid uint) ([]uint, error) {
	flashcards := []Flashcard{}
	for _, v := range req {
		flashcards = append(flashcards, Flashcard{
			Name:      v.Name,
			Content:   v.Content,
			UserID:    userid,
			UpdatedAt: time.Now(),
			Score:     1,
		})
	}

	result := gorm.WithResult()
	err := gorm.G[[]Flashcard](c.DB, result).Create(ctx, &flashcards)

	ids := []uint{}
	for _, v := range flashcards {
		ids = append(ids, v.ID)
	}

	return ids, err
}

func (c *DBConnector) DeleteFlashcard(id uint, uid uint) bool {
	_, err := c.GetFlashcard(id, uid)
	if err != nil {
		return false
	}

	err = c.DB.Transaction(func(tx *gorm.DB) error {
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}

		err := c.DB.Exec("DELETE FROM `subtopics_flashcards` WHERE flashcard_id = ?", id).Error
		if err != nil {
			return err
		}

		return c.deleteFlashcardWithoutTransaction(id, uid)
	})

	if err != nil {
		logr.Errorf("[DELETE FLASHCARD] Delete transaction failed: %v", err)
		return false
	} else {
		return true
	}
}

func (c *DBConnector) deleteFlashcardSubtopicLinkWithoutTransaction(flashcardId uint, subtopicId uint) error {
	return c.DB.Exec("DELETE FROM `subtopics_flashcards` WHERE flashcard_id = ? AND subtopic_id = ?", flashcardId, subtopicId).Error
}

func (c *DBConnector) deleteFlashcardWithoutTransaction(id uint, uid uint) error {
	if rows, err := gorm.G[Flashcard](c.DB).Where("id = ? AND user_id = ?", id, uid).Delete(ctx); err != nil || rows == 0 {
		if err != nil {
			return err
		} else {
			return gorm.ErrRecordNotFound
		}
	}

	return nil
}

func (c *DBConnector) BatchUpdateFlashcardScore(mapping map[uint]float64, uid uint) bool {
	flashcards, err := gorm.G[Flashcard](c.DB).Where("id IN ?", maps.Keys(mapping)).Find(ctx)
	if err != nil {
		return false
	}

	if len(flashcards) != len(mapping) {
		return false
	}

	for i, v := range flashcards {
		flashcards[i].Score = mapping[v.ID]
	}

	if err := c.DB.Save(&flashcards).Error; err != nil {
		logr.Debugf("%v", err)
		return false
	}
	return true
}

func (c *DBConnector) CompleteFlashcard(id uint, uid uint) bool {
	flashcard, err := c.GetFlashcard(id, uid)
	if err != nil {
		return false
	}

	flashcard.CompletionCount += 1
	flashcard.UpdatedAt = time.Now()

	if err := c.DB.Save(&flashcard).Error; err != nil {
		logr.Debugf("%v", err)
		return false
	}
	return true
}
