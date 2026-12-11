package model

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/TwiN/logr"
	"gorm.io/gorm"
)

func (c *DBConnector) GetAsset(id uint, uid uint) (Asset, error) {
	return gorm.G[Asset](c.DB).Where("id = ? AND user_id = ?", id, uid).First(ctx)
}

func (c *DBConnector) UpdateAsset(id uint, req UpdateAssetRequest, uid uint) bool {
	asset, err := c.GetAsset(id, uid)
	if err != nil {
		return false
	}

	asset.Icon = dereferenceOrDefault(req.Icon, asset.Icon)
	asset.Name = dereferenceOrDefault(req.Name, asset.Name)
	asset.UpdatedAt = time.Now()

	if c.DB.Save(&asset).Error != nil {
		return false
	}
	return true
}

func (c *DBConnector) CreateAsset(req CreateAssetRequest, userid uint) (uint, bool) {
	asset := Asset{
		Name:      req.Name,
		MediaType: req.MediaType,
		Icon:      req.Icon,
		UserID:    userid,
		UpdatedAt: time.Now(),
	}

	result := gorm.WithResult()
	err := gorm.G[Asset](c.DB, result).Create(ctx, &asset)
	if err != nil {
		return 0, false
	}
	return asset.ID, true
}

func (c *DBConnector) DeleteAsset(id uint, uid uint) bool {
	var fpath string
	err := c.DB.Transaction(func(tx *gorm.DB) error {
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}

		var err error
		err = c.DB.Exec("DELETE FROM `subtopics_assets` WHERE asset_id = ?", id).Exec("DELETE FROM `subjects_assets` WHERE asset_id = ?", id).Error
		if err != nil {
			return err
		}

		fpath, err = c.deleteAssetWithoutTransaction(id, uid)
		return err
	})

	if err != nil {
		logr.Errorf("[DELETE ASSETS] Delete transaction failed: %v", err)
		return false
	} else {
		deleteAssetOnDriveFromFilepath(fpath)
		return true
	}
}

func deleteAssetOnDriveFromFilepath(file string) error {
	err := os.Remove(file)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	return nil
}

func (c *DBConnector) deleteAssetSubtopicLinkWithoutTransaction(assetId uint, subtopicId uint) error {
	return c.DB.Exec("DELETE FROM `subtopics_assets` WHERE asset_id = ? AND subtopic_id = ?", assetId, subtopicId).Error
}

func (c *DBConnector) deleteAssetSubjectLinkWithoutTransaction(assetId uint, subtopicId uint) error {
	return c.DB.Exec("DELETE FROM `subjects_assets` WHERE asset_id = ? AND subject_id = ?", assetId, subtopicId).Error
}

func (c *DBConnector) deleteAssetWithoutTransaction(id uint, uid uint) (string, error) {
	asset, err := c.GetAsset(id, uid)
	if err != nil {
		return "", err
	}

	if rows, err := gorm.G[Asset](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
		if err != nil {
			return "", err
		} else {
			return "", gorm.ErrRecordNotFound
		}
	}

	fpath := filepath.Join((*c.Config).Datadir, "assets", strconv.FormatUint(uint64(id), 10)+"."+MEDIA_TYPE_MAP[asset.MediaType])

	return fpath, nil
}
