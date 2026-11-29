package model

import (
	"errors"
	"time"

	"github.com/TwiN/logr"
	"gorm.io/gorm"
)

func (c *DBConnector) GetSubject(id uint, uid uint) (Subject, error) {
	return gorm.G[Subject](c.DB).Where("id = ? AND user_id = ?", id, uid).Preload("Assets", nil).First(ctx)
}

func (c *DBConnector) UpdateSubject(id uint, req UpdateSubjectRequest, uid uint) bool {
	subject, err := c.GetSubject(id, uid)
	if err != nil {
		return false
	}

	subject.Icon = dereferenceOrDefault(req.Icon, subject.Icon)
	subject.Name = dereferenceOrDefault(req.Name, subject.Name)
	subject.UpdatedAt = time.Now()

	if c.DB.Save(&subject).Error != nil {
		return false
	}
	return true
}

func (c *DBConnector) CreateSubject(req CreateSubjectRequest, userid uint) (uint, bool) {
	subject := Subject{
		Name:      req.Name,
		Icon:      req.Icon,
		UserID:    userid,
		UpdatedAt: time.Now(),
	}

	result := gorm.WithResult()
	err := gorm.G[Subject](c.DB, result).Create(ctx, &subject)
	if err != nil {
		return 0, false
	}
	return subject.ID, true
}

func (c *DBConnector) DeleteSubject(id uint, uid uint) bool {
	_, err := c.GetSubject(id, uid)
	if err != nil {
		return false
	}

	var assetFileList []string
	err = c.DB.Transaction(func(tx *gorm.DB) error {
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}

		assetFileList, err = c.deleteSubjectWithoutTransaction(id, uid)
		return err
	})

	if err != nil {
		logr.Errorf("[DELETE SUBJECT] Delete transaction failed: %v", err)
		return false
	} else {
		for _, file := range assetFileList {
			err := deleteAssetOnDriveFromFilepath(file)
			if err != nil {
				logr.Errorf("[DELETE SUBJECT] failed to delete asset with error: %v", err)
			}
		}

		return true
	}
}

func (c *DBConnector) deleteSubjectWithoutTransaction(id uint, uid uint) ([]string, error) {
	// Delete flashcards (if possible)
	assets, err := gorm.G[uint](c.DB).Raw("SELECT asset_id FROM subjects_assets WHERE subject_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var assetFileList []string
	for _, asset := range assets {
		if err := c.deleteAssetSubjectLinkWithoutTransaction(asset, id); err != nil {
			return nil, err
		}

		file, err := c.deleteAssetWithoutTransaction(asset, uid)
		if err != nil {
			// Foreign key constraint is an allowed failure because then the asset was simply linked to other subjects or subtopics
			if !errors.Is(err, gorm.ErrForeignKeyViolated) {
				return nil, err
			}
		} else {
			assetFileList = append(assetFileList, file)
		}
	}

	subtopics, err := gorm.G[uint](c.DB).Raw("SELECT id FROM subtopics WHERE subject_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}
	for _, subtopic := range subtopics {
		files, err := c.deleteSubtopicWithoutTransaction(subtopic, uid)
		assetFileList = append(assetFileList, files...)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		}
	}

	// Actually delete the subject
	if rows, err := gorm.G[Subject](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
		if err != nil {
			return nil, err
		} else {
			return nil, gorm.ErrRecordNotFound
		}
	}

	return assetFileList, nil
}
