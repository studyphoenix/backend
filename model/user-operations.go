package model

import (
	"gorm.io/gorm"
)

func (db *DBConnector) GetUserByOIDCUserID(userid string) (User, bool) {
	user, err := gorm.G[User](db.DB).Where("uid = ?", userid).First(ctx)
	if err != nil {
		return User{
			Uid: userid,
		}, false
	}
	return user, true
}

func (db *DBConnector) SetUserAgreedToEthics(userid uint) error {
	user, err := gorm.G[User](db.DB).Where("id = ?", userid).First(ctx)
	if err != nil {
		return err
	}
	user.EthicsAgreed = true

	return db.DB.Save(&user).Error
}

func (db *DBConnector) UpdateOrCreateUser(userid string, username string) User {
	user, exists := db.GetUserByOIDCUserID(userid)
	wasUpdated := false
	if !exists {
		user = User{
			Uid:          userid,
			Username:     username,
			EthicsAgreed: false,
		}
		wasUpdated = true
	} else {
		if user.Username != username {
			user.Username = username
			wasUpdated = true
		}
	}
	if wasUpdated {
		u := User{}
		db.DB.Save(&user).First(&u)
		if !exists {
			db.CreateSettings(u.ID)
		}
		return u
	} else {
		return user
	}
}
