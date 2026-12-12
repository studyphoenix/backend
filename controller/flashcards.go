package controller

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/studyphoenix/backend/httputil"
	"github.com/studyphoenix/backend/model"
)

// Request handler to create a new flashcard
//
// @Summary 	Create a new flashcard
// @Description	Creates a new flashcard linked to the current user
// @Tags		flashcards
// @Produce		json
// @Param 		payload body model.CreateFlashcardRequest true "flashcard details to store"
// @Success		201	{object}		CreatedResponse
// @Success		400	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/create [put]
func (m *Controller) CreateFlashcard(c *gin.Context) {
	var req model.CreateFlashcardRequest
	err := c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to create flashcard: ", err))
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}
	id, err := m.db.CreateFlashcard(req, uid)
	if err == nil {
		c.JSON(201, CreatedResponse{
			Id: id,
		})
	} else {
		logr.Debugf("Failed to create flashcard, error: %v", err)
		httputil.NewError(c, 500, errors.New("ERR_CREATE_FLASHCARD"))
		c.Abort()
	}
}

// Request handler to bulk-create new flashcards
//
// @Summary 	Bulk create new flashcards
// @Description	Creates all the flashcards specified in the body
// @Tags		flashcards
// @Produce		json
// @Param 		payload body []model.CreateFlashcardRequest true "flashcards details to store"
// @Success		201	{object}		[]uint
// @Success		400	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/bulk [put]
func (m *Controller) BulkCreateFlashcard(c *gin.Context) {
	var req []model.CreateFlashcardRequest
	err := c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to create flashcard: ", err))
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}
	ids, err := m.db.BulkCreateFlashcard(req, uid)
	if err == nil {
		c.JSON(201, ids)
	} else {
		logr.Debugf("Failed to create flashcards, error: %v", err)
		httputil.NewError(c, 500, errors.New("ERR_CREATE_FLASHCARD"))
		c.Abort()
	}
}

// Request handler to get a flashcard
//
// @Summary 	Get the specified flashcard
// @Description	Returns the specified flashcard details, including extra metadata
// @Tags		flashcards
// @Produce		json
// @Param 		id path string true "The id of the flashcard to retrieve"
// @Success		200	{object}		model.Flashcard
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/get/{id} [get]
func (m *Controller) GetFlashcard(c *gin.Context) {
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

	chat, err := m.db.GetFlashcard(uint(id), uid)
	if err != nil {
		logr.Debugf("Failed to get flashcard, error: %v", err)
		c.AbortWithStatus(404)
		return
	}
	c.JSON(200, chat)
}

// Request handler to update a flashcard
//
// @Summary 	Updates the specified flashcard
// @Description	Updates the flashcard. Note that all attributes in the body are optional and if omitted, will not be updated
// @Tags		flashcards
// @Produce		json
// @Param 		id path string true "The id of the flashcard to update"
// @Param 		payload body model.UpdateFlashcardRequest true "Flashcard details to update with. All attributes optional!"
// @Success		204	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "flashcard not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/update/{id} [patch]
func (m *Controller) UpdateFlashcard(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	var req model.UpdateFlashcardRequest
	err = c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to update flashcard, error: ", err))
		c.Abort()
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	err = m.db.UpdateFlashcard(uint(id), req, uid)
	if err == nil {
		c.JSON(204, nil)
	} else {
		logr.Debugf("Failed to update flashcard, error: %v", err)
		c.JSON(404, nil)
	}
}

// Request handler to mark a flashcard as completed (again)
//
// @Summary 	Mark flashcard as completed (again)
// @Description	Increments the completion count of the specified flashcard by one. Request body is ignored
// @Tags		flashcards
// @Produce		json
// @Param 		id path string true "The id of the flashcard to mark"
// @Success		204	{object}		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "flashcard not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/complete/{id} [patch]
func (m *Controller) CompleteFlashcard(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		logr.Debug(fmt.Sprint(err))
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	if m.db.CompleteFlashcard(uint(id), uid) {
		c.JSON(204, nil)
	} else {
		c.JSON(404, nil)
	}
}

type BatchUpdateScoreRequest map[uint]float64

// Request handler to batch update the flashcard scores
//
// @Summary 	Batch update the flashcard scores
// @Description	Updates the scores of all specified flashcards
// @Tags		flashcards
// @Produce		json
// @Param 		payload body BatchUpdateScoreRequest true "a mapping of flashcard ids to their new scores"
// @Success		204	{object}		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "flashcards not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/scores [post]
func (m *Controller) BatchUpdateScores(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	var req BatchUpdateScoreRequest
	err := c.BindJSON(&req)
	if err != nil {
		logr.Debug(fmt.Sprint("Failed to parse body to update flashcard scores, error: ", err))
		c.Abort()
		return
	}

	if m.db.BatchUpdateFlashcardScore(req, uid) {
		c.JSON(204, nil)
	} else {
		c.JSON(404, nil)
	}
}

// Request handler to delete a flashcard
//
// @Summary 	Deletes the given flashcard
// @Description	Deletes the given flashcard including all subtopics, assets and flashcards.
// @Tags		flashcards
// @Produce		json
// @Param 		id path string true "The id of the flashcard to update"
// @Success		204	{object}		nil
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure 	404 {object} 		nil "flashcard not found"
// @Failure		500	{object}		httputil.HTTPError
// @Router		/flashcards/delete/{id} [delete]
func (m *Controller) DeleteFlashcard(c *gin.Context) {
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

	if m.db.DeleteFlashcard(uint(id), uid) {
		c.JSON(204, nil)
	} else {
		c.JSON(404, nil)
	}
}
