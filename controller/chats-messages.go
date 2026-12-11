package controller

import (
	"fmt"
	"strconv"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/studyphoenix/backend/model"
)

// Request handler to create a new subject
//
// @Summary 	Add a new chat message to the chat with id `{id}`
// @Description	Creates a new subject linked to the current user
// @Tags		chats
// @Produce		json
// @Param 		id path string true "The id of the chat to create this message for"
// @Param 		payload body model.AddChatMessageRequest true "Chat messages to store"
// @Success		201	{object}		CreatedResponse
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/chats/messages/add/{id} [put]
func (m *Controller) AddChatMessageToChat(c *gin.Context) {
	chatId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	var req model.AddChatMessageRequest
	err = c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to create chat message: ", err))
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	id, ok := m.db.CreateChatMessage(req, uint(chatId), uid)
	if ok {
		c.JSON(201, CreatedResponse{
			Id: id,
		})
	} else {
		c.AbortWithStatus(404)
	}
}

// Request handler to update a chat message
//
// @Summary 	Updates the specified chat message
// @Description	Updates the chat message. Note that all attributes in the body are optional and if omitted, will not be updated
// @Tags		chats
// @Produce		json
// @Param 		id path string true "The id of the chat message to update"
// @Param 		payload body model.UpdateChatMessageRequest true "Message content to update. All attributes optional!"
// @Success		204	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "message not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/chats/messages/update/{id} [patch]
func (m *Controller) UpdateChatMessage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	var req model.UpdateChatMessageRequest
	err = c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to update chat message, error: ", err))
		c.Abort()
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	if m.db.UpdateChatMessage(uint(id), req, uid) {
		c.JSON(204, nil)
	} else {
		c.JSON(404, nil)
	}
}

// Request handler to clear all chat messages of a chat
//
// @Summary 	Clears all chat messages of the given chat
// @Description	Clears all chat messages of the given chat. If you only need bulk delete, a new endpoint is needed
// @Tags		chats
// @Produce		json
// @Param 		id path string true "The id of the chat to clear its messages"
// @Success		204	{object}		nil
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "chat not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/chats/clear/{id} [delete]
func (m *Controller) ClearChatMessages(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	if err := m.db.ClearChatMessages(uint(id), uid); err != nil {
		logr.Errorf("Failed to clear the chat messages of chat %d with error %v", id, err)
		c.JSON(404, nil)
	} else {
		c.JSON(204, nil)
	}
}

// Request handler to delete a chat message
//
// @Summary 	Deletes the given chat message
// @Description	Deletes the given chat message, when applicable
// @Tags		chats
// @Produce		json
// @Param 		id path string true "The id of the chat message to delete"
// @Success		204	{object}		nil
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "chat or message not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/chats/messages/delete/{id} [delete]
func (m *Controller) DeleteChatMessage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	if m.db.DeleteChatMessage(uint(id), uid) {
		c.JSON(204, nil)
	} else {
		c.JSON(404, nil)
	}
}
