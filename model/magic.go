package model

import (
	"crypto/rand"
	"net/url"

	"gorm.io/gorm"
)

type MagicLinkCreateRequest struct {
	ApiKey string `json:"apiKey" binding:"required,min=5,max=100,printascii" validate:"required" example:"magic_key_api_key_test_mode_studyphoenix"`
	Users  []struct {
		Username string `json:"username" binding:"required,printascii,min=4,max=100" validate:"required" example:"magic"`
		Group    *uint  `json:"group" binding:"required" validate:"required" example:"1"`    // group is the mode the user should test
		Ordering *uint  `json:"ordering" binding:"required" validate:"required" example:"1"` // The ordering of the A/B test. 0 is list first, 1 is tree first
	} `json:"users" binding:"required,dive" validate:"required"`
}

func (db *DBConnector) LoginWithMagic(magic string) (User, error) {
	user, err := gorm.G[User](db.DB).Where("magic = ?", magic).First(ctx)
	return user, err
}

func (db *DBConnector) CreateUserMagic(req MagicLinkCreateRequest) ([]string, error) {
	users := []User{}
	magic := []string{}
	path, err := url.JoinPath(db.Config.Urls.BackendURL, "/magic/login")
	if err != nil {
		return nil, err
	}
	for _, user := range req.Users {
		m := rand.Text()
		magic = append(magic, path+"?magic="+m)
		users = append(users, User{
			Uid:          "magic-user",
			EthicsAgreed: false,
			Username:     user.Username,
			Ordering:     user.Ordering,
			Group:        user.Group,
			Magic:        &m,
			Settings: Settings{
				AnswerLength:         "default",
				AnswerInBulletPoints: false,
				RestrictToSources:    false,
			},
		})
	}

	result := gorm.WithResult()
	err = gorm.G[[]User](db.DB, result).Create(ctx, &users)
	if err != nil {
		return nil, err
	}

	userIds := []uint{}
	for _, u := range users {
		userIds = append(userIds, u.ID)
	}
	err = db.CreateTechTreeForUsers(userIds)
	if err != nil {
		return nil, err
	}

	return magic, nil
}
