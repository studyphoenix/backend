package controller

import (
	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/studyphoenix/backend/model"
)

// Request handler to mark that user has agreed to ethics form
//
// @Summary		Logs a user in using a magic link
// @Description	Updates the user to mark as "having accepted ethics agreement"
// @Tags		user
// @Produce		json
// @Success		307	{object}		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/magic/login [get]
func (m *Controller) LoginUserUsingMagicLink(c *gin.Context) {
	ses := sessions.Default(c)
	uid, ok := ses.Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}
	if err := m.db.SetUserAgreedToEthics(uid); err != nil {
		c.JSON(204, nil)
	} else {
		c.AbortWithStatus(500)
	}
}

// Request handler to create new user(s) plus magic links
//
// @Summary		Logs a user in using a magic link
// @Description	Creates a
// @Tags		user
// @Produce		json
// @Param		payload body model.MagicLinkCreateRequest true "The user(s) to create, plus api key"
// @Success		201	{object}		nil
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

	if m.db.Config.ApiKey == "" || m.db.Config.ApiKey != req.ApiKey {
		logr.Warnf("Attempted to create magic link users without proper authentication from IP '%s'", c.ClientIP())
		c.AbortWithStatus(401)
		return
	}

	uid := 0
	if err := m.db.SetUserAgreedToEthics(uint(uid)); err != nil {
		c.JSON(204, nil)
	} else {
		c.AbortWithStatus(500)
	}
}
