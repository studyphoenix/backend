package model

import "gorm.io/gorm"

type MagicLinkCreateRequest struct {
	ApiKey string `json:"apiKey" binding:"required,min=5,max=100,printascii" validate:"required"`
	Users  []struct {
		Username string `json:"username" binding:"required,printascii,min=4,max=100" validate:"required"`
		Group    uint   `json:"group" binding:"required" validate:"required"`    // group is the mode the user should test
		Ordering uint   `json:"ordering" binding:"required" validate:"required"` // The ordering of the A/B test. 0 is list first, 1 is tree first
	} `json:"users" binding:"required,dive" validate:"required"`
}

type MagicLinkQuery struct {
	Key string `json:"magic" binding:"required"`
}

func (db *DBConnector) CreateUserMagic(req MagicLinkCreateRequest) error {
	users := []User{}
	for _, user := range req.Users {
		users = append(users, User{
			Uid:          "magic-user",
			EthicsAgreed: false,
			Username:     user.Username,
		})
	}

	if err := gorm.G[[]User](db.DB).Create(ctx, &users); err != nil {
		return err
	}

	return nil
}
