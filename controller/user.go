package controller

import (
	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type UserProfileResponse struct {
	Username     string `json:"username" example:"My Nice Username"`
	Email        string `json:"email" example:"jane.doe@example.com"`
	Group        *uint  `json:"group,omitempty" validate:"optional"`
	Ordering     *uint  `json:"ordering,omitempty" validate:"optional"`
	EthicsAgreed bool   `json:"ethicsAgreed"`
	UserID       uint   `json:"userId"`
}

// Request handler to get a user's profile
//
// @Summary		Show user profile
// @Description	Get user's profile. Includes username
// @Tags		user
// @Produce		json
// @Success		200	{object}		UserProfileResponse
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/user/profile [get]
func (*Controller) GetUserProfile(c *gin.Context) {
	ses := sessions.Default(c)
	username, ok := ses.Get("username").(string)
	email, okEmail := ses.Get("email").(string)
	ethics, okEthics := ses.Get("ethics").(bool)
	userid, okUserId := ses.Get("userid").(uint)
	if !ok || !okEmail || !okEthics || !okUserId {
		c.AbortWithStatus(401)
		return
	}

	// Only send if both are present
	group, okGroup := ses.Get("group").(uint)
	ordering, okOrdering := ses.Get("ordering").(uint)
	if okGroup && okOrdering {
		c.JSON(200, UserProfileResponse{Username: username, Email: email, Group: &group, Ordering: &ordering, EthicsAgreed: ethics, UserID: userid})
	} else {
		logr.Debug("No user ordering or group!")
		c.JSON(200, UserProfileResponse{Username: username, Email: email, EthicsAgreed: ethics, UserID: userid})
	}
}

// Request handler to mark that user has agreed to ethics form
//
// @Summary		Mark that user agreed to ethics form
// @Description	Updates the user to mark as "having accepted ethics agreement"
// @Tags		user
// @Produce		json
// @Success		204	{object}		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/user/ethics-agree [post]
func (m *Controller) MarkUserAsEthicsAgreed(c *gin.Context) {
	ses := sessions.Default(c)
	uid, ok := ses.Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}
	if err := m.db.SetUserAgreedToEthics(uid); err == nil {
		ses.Set("ethics", true)
		ses.Save()

		c.JSON(204, nil)
	} else {
		c.AbortWithStatus(500)
	}
}
