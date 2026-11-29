package model

import (
	"errors"
	"time"

	"github.com/TwiN/logr"
	"gorm.io/gorm"
)

func (c *DBConnector) GetSubtopic(id uint, uid uint) (Subtopic, error) {
	return gorm.G[Subtopic](c.DB).Where("id = ? AND user_id = ?", id, uid).Preload("Children", nil).Preload("Assets", nil).Preload("Chats", nil).First(ctx)
}

func (c *DBConnector) UpdateSubtopic(id uint, req UpdateSubtopicRequest, uid uint) bool {
	subtopic, err := c.GetSubtopic(id, uid)
	if err != nil {
		logr.Errorf("[UPDATE SUBTOPIC] Failed to retrieve subtopic: %v", err)
		return false
	}

	subtopic.Icon = dereferenceOrDefault(req.Icon, subtopic.Icon)
	subtopic.Name = dereferenceOrDefault(req.Name, subtopic.Name)
	subtopic.SubjectID = dereferenceOrDefault(req.Subject, subtopic.SubjectID)
	subtopic.Progress = dereferenceOrDefault(req.Progress, subtopic.Progress)
	subtopic.UpdatedAt = time.Now()

	if err := c.DB.Save(&subtopic).Error; err != nil {
		logr.Errorf("[UPDATE SUBTOPIC] Failed to save changes: %v", err)
		return false
	}
	return true
}

func (c *DBConnector) CreateSubtopic(req CreateSubtopicRequest, userid uint) (uint, bool) {
	subtopic := Subtopic{
		Name:      req.Name,
		Icon:      req.Icon,
		UserID:    userid,
		SubjectID: req.Subject,
		Progress:  req.Progress,
		UpdatedAt: time.Now(),
	}

	result := gorm.WithResult()
	err := gorm.G[Subtopic](c.DB, result).Create(ctx, &subtopic)
	if err != nil {
		logr.Errorf("[CREATE SUBTOPIC] Could not update: %v", err)
		return 0, false
	}
	return subtopic.ID, true
}

func (c *DBConnector) DeleteSubtopic(id uint, uid uint) bool {
	_, err := c.GetSubtopic(id, uid)
	if err != nil {
		logr.Errorf("[DELETE SUBTOPIC] Could not find subtopic to delete: %v", err)
		return false
	}

	var assetFileList []string
	err = c.DB.Transaction(func(tx *gorm.DB) error {
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}

		assetFileList, err = c.deleteSubtopicWithoutTransaction(id, uid)
		return err
	})

	if err != nil {
		logr.Errorf("[DELETE SUBTOPIC] Delete transaction failed: %v", err)
		return false
	} else {
		// Delete the assets
		for _, file := range assetFileList {
			err := deleteAssetOnDriveFromFilepath(file)
			if err != nil {
				logr.Errorf("[DELETE SUBTOPIC] failed to delete asset on drive with error: %v", err)
			}
		}
		return true
	}
}

func (c *DBConnector) deleteSubtopicSubtopicLinkWithoutTransaction(parent uint, child uint) error {
	return c.DB.Exec("DELETE FROM `subtopics_subtopics` WHERE subtopic_id = ? AND child_id = ?", parent, child).Error
}

// Use this function to delete a subtopic without starting a new transaction.
// Useful to chain it into another transaction
func (c *DBConnector) deleteSubtopicWithoutTransaction(id uint, uid uint) ([]string, error) {
	// Delete assets (if possible)
	assets, err := gorm.G[uint](c.DB).Raw("SELECT asset_id FROM subtopics_assets WHERE subtopic_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var assetFileList []string
	for _, asset := range assets {
		if err := c.deleteAssetSubtopicLinkWithoutTransaction(asset, id); err != nil {
			return nil, err
		}

		file, err := c.deleteAssetWithoutTransaction(asset, uid)
		if err != nil {
			// Foreign key constraint is an allowed failure because then the asset was simply linked to other subtopics or subjects
			if !errors.Is(err, gorm.ErrForeignKeyViolated) {
				return nil, err
			} else {
				assetFileList = append(assetFileList, file)
			}
		}
	}

	// Delete subtopics (if possible)
	subtopics, err := gorm.G[uint](c.DB).Raw("SELECT child_id FROM subtopics_subtopics WHERE subtopic_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}
	for _, subtopic := range subtopics {
		if err := c.deleteSubtopicSubtopicLinkWithoutTransaction(id, subtopic); err != nil {
			return nil, err
		}

		files, err := c.deleteSubtopicWithoutTransaction(subtopic, uid)
		if err != nil {
			// Foreign key constraint is an allowed failure because then the subtopic was simply linked to other subtopics
			if !errors.Is(err, gorm.ErrForeignKeyViolated) {
				return nil, err
			}
		} else {
			assetFileList = append(assetFileList, files...)
		}
	}

	// Delete flashcards (if possible)
	flashcards, err := gorm.G[uint](c.DB).Raw("SELECT flashcard_id FROM subtopics_flashcards WHERE subtopic_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}
	for _, flashcard := range flashcards {
		if err := c.deleteFlashcardSubtopicLinkWithoutTransaction(flashcard, id); err != nil {
			return nil, err
		}

		if err := c.deleteFlashcardWithoutTransaction(flashcard, uid); err != nil {
			// Foreign key constraint is an allowed failure because then the flashcard was simply linked to other subtopics
			if !errors.Is(err, gorm.ErrForeignKeyViolated) {
				return nil, err
			}
		}
	}

	// Delete chats (if possible)
	chats, err := gorm.G[uint](c.DB).Raw("SELECT chat_id FROM subtopics_chats WHERE subtopic_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}
	for _, chat := range chats {
		if err := c.deleteChatSubtopicLinkWithoutTransaction(chat, id); err != nil {
			return nil, err
		}

		if err := c.deleteChatWithoutTransaction(chat, uid); err != nil {
			// Foreign key constraint is an allowed failure because then the chat was simply linked to other subtopics
			if !errors.Is(err, gorm.ErrForeignKeyViolated) {
				return nil, err
			}
		}
	}

	// Actually delete the subtopic
	if rows, err := gorm.G[Subtopic](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
		if err != nil {
			return nil, err
		} else {
			return nil, gorm.ErrRecordNotFound
		}
	}

	return assetFileList, nil
}
