package controller

import (
	"errors"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/studyphoenix/backend/model"
	"gorm.io/gorm"
)

// Request handler to mark that user has agreed to ethics form
//
// @Summary		Logs a user in using a magic link
// @Description.markdown magic-login
// @Tags		magic
// @Produce		json
// @Success		307	{object}		nil
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		nil
// @Router		/magic/login [get]
func (m *Controller) LoginUserUsingMagicLink(c *gin.Context) {
	magic := c.Query("magic")
	if len(magic) < 10 {
		c.String(401, "The provided magic link is not tied to any user. Please verify that it is correct and try again")
		return
	}
	user, err := m.db.LoginWithMagic(magic)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatus(401)
		} else {
			c.AbortWithStatus(500)
		}
	} else {
		ses := sessions.Default(c)
		ses.Set("username", user.Username)
		ses.Set("userid", user.ID)

		// Placeholder email, as we don't know the actual email
		ses.Set("email", "example@example.org")

		// Set the group and ordering attributes (cached in session to reduce DB queries)
		if user.Group != nil && user.Ordering != nil {
			ses.Set("group", *user.Group)
			ses.Set("ordering", *user.Ordering)
		}
		ses.Set("ethics", user.EthicsAgreed)

		// Authorize the user
		ses.Set("jhid_auth", true)
		ses.Set("jhid_uid", "magic")
		err := ses.Save()
		if err != nil {
			logr.Debugf("Failed to save session to store, error: %v", err)
			c.Redirect(307, m.db.Config.Urls.DefaultRedirect+"?err=session-save")
			return
		}

		c.Redirect(307, m.db.Config.Urls.DefaultRedirect)
	}
}

// Request handler to create new user(s) plus magic links
//
// @Summary		Create new users with magic
// @Description.markdown magic-create
// @Tags		magic
// @Produce		json
// @Param		payload body model.MagicLinkCreateRequest true "The user(s) to create, plus api key"
// @Success		201	{object}		[]string
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/magic/create [put]
func (m *Controller) CreateUserWithMagicLink(c *gin.Context) {
	var req model.MagicLinkCreateRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		logr.Debugf("Failed to decode body for magic link user create request. Error: %v", err)
		c.AbortWithStatus(400)
		return
	}

	if m.db.Config.ApiKey == nil || *m.db.Config.ApiKey != req.ApiKey {
		logr.Warnf("Attempted to create magic link users without proper authentication from IP '%s'", c.ClientIP())
		c.AbortWithStatus(401)
		return
	}

	if magics, err := m.db.CreateUserMagic(req); err == nil {
		c.JSON(201, magics)
	} else {
		c.AbortWithStatus(500)
	}
}
