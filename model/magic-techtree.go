package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

func (c *DBConnector) CreateTechTreeForUsers(users []uint) error {
	err := c.DB.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}
		subjects := []Subject{}

		for _, user := range users {
			// Subject 1
			subjects = append(subjects, Subject{
				UserID:    user,
				UpdatedAt: time.Now(),
				Name:      "",
				Icon:      "",
			})
			// Subject 2
			subjects = append(subjects, Subject{
				UserID:    user,
				UpdatedAt: time.Now(),
				Name:      "",
				Icon:      "",
			})
		}

		result := gorm.WithResult()
		err := gorm.G[[]Subject](tx, result).Create(ctx, &subjects)
		if err != nil {
			return err
		}

		// TODO: Create the tech tree
		subtopicsCreate := []SubtopicCreate{}
		edges := []Edge{}

		for _, subject := range subjects {
			err := c.BulkCreateTechTreeForSubject(CreateSubtopicBulkRequest{
				SubjectID: subject.ID,
				Subtopics: subtopicsCreate,
				Edges:     edges,
			}, subject.UserID)
			if err != nil {
				return err
			}
		}

		return nil
	})

	return err
}
