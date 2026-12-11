package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

const SUBJECT_ONE_NAME = "Neuroinformatics"
const SUBJECT_ONE_ICON = "mdi-head-snowflake"
const SUBJECT_TWO_NAME = "Power markets"
const SUBJECT_TWO_ICON = "mdi-finance"

func (c *DBConnector) CreateTechTreeForUsers(users []uint) error {
	err := c.DB.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		c := DBConnector{
			Config: c.Config,
			DB:     tx,
		}
		subjects := []Subject{}

		for _, user := range users {
			subjects = append(subjects, Subject{
				UserID:    user,
				UpdatedAt: time.Now(),
				Name:      SUBJECT_ONE_NAME,
				Icon:      SUBJECT_ONE_ICON,
			}, Subject{
				UserID:    user,
				UpdatedAt: time.Now(),
				Name:      SUBJECT_TWO_NAME,
				Icon:      SUBJECT_TWO_ICON,
			})
		}

		result := gorm.WithResult()
		err := gorm.G[[]Subject](tx, result).Create(ctx, &subjects)
		if err != nil {
			return err
		}

		progress_full := uint(100)

		// Subject 1
		subjectOneSubtopics := []SubtopicCreate{}
		subjectOneEdges := []Edge{}
		subjectOneSubtopics = append(subjectOneSubtopics,
			SubtopicCreate{TempID: 1, Name: "Neuroinformatics", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 2, Name: "Neuron Structure", Icon: new("mdi-sitemap"), Progress: &progress_full},
			SubtopicCreate{TempID: 3, Name: "Computations in single Neurons", Icon: new("mdi-sitemap"), Progress: &progress_full}, // exceeds 22-character name limit
			SubtopicCreate{TempID: 4, Name: "Resting Potentials", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 5, Name: "Action Potentials", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 6, Name: "Membrane Exchange", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 7, Name: "Synapses", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 8, Name: "Cable function", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 9, Name: "Circuit Modelling", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 10, Name: "Computations in Populations", Icon: new("mdi-sitemap"), Progress: &progress_full}, // too long
			SubtopicCreate{TempID: 11, Name: "CNNs", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 12, Name: "ANNs", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 13, Name: "Neural models", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 14, Name: "Neural Plasticity", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 15, Name: "Neuromorphic Engineering", Icon: new("mdi-sitemap")}, // too long
		)

		subjectOneEdges = append(subjectOneEdges,
			Edge{From: 1, To: 2},
			Edge{From: 1, To: 3},
			Edge{From: 2, To: 4},
			Edge{From: 4, To: 5},
			Edge{From: 4, To: 6},
			Edge{From: 4, To: 7},
			Edge{From: 6, To: 8},
			Edge{From: 5, To: 9},
			Edge{From: 8, To: 9},
			Edge{From: 3, To: 10},
			Edge{From: 10, To: 11},
			Edge{From: 10, To: 12},
			Edge{From: 11, To: 13},
			Edge{From: 12, To: 13},
			Edge{From: 7, To: 14},
			Edge{From: 13, To: 14},
			Edge{From: 9, To: 15},
			Edge{From: 14, To: 15},
		)

		// Subject 2
		subjectTwoSubtopics := []SubtopicCreate{}
		subjectTwoEdges := []Edge{}
		subjectTwoSubtopics = append(subjectTwoSubtopics,
			SubtopicCreate{TempID: 1, Name: "Power Markets", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 2, Name: "Electricity spot markets", Icon: new("mdi-sitemap")}, // too long
			SubtopicCreate{TempID: 3, Name: "Energy Economics", Icon: new("mdi-sitemap"), Progress: &progress_full},
			SubtopicCreate{TempID: 4, Name: "Hydro Power", Icon: new("mdi-sitemap"), Progress: &progress_full},
			SubtopicCreate{TempID: 5, Name: "Futures Market", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 6, Name: "Forward Contracts", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 7, Name: "Price formation", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 8, Name: "Ancillary Services", Icon: new("mdi-sitemap"), Progress: &progress_full},
			SubtopicCreate{TempID: 9, Name: "Hedging", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 10, Name: "Portfolio management", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 11, Name: "Balancing Groups", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 12, Name: "Options", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 13, Name: "Data Analytics", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 14, Name: "Production Patterns", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 15, Name: "HPFC", Icon: new("mdi-sitemap")},
			SubtopicCreate{TempID: 16, Name: "Risk Management", Icon: new("mdi-sitemap")},
		)
		subjectTwoEdges = append(subjectTwoEdges,
			Edge{From: 1, To: 2},
			Edge{From: 1, To: 3},
			Edge{From: 1, To: 4},
			Edge{From: 2, To: 5},
			Edge{From: 2, To: 6},
			Edge{From: 2, To: 7},
			Edge{From: 5, To: 9},
			Edge{From: 6, To: 9},
			Edge{From: 9, To: 12},
			Edge{From: 12, To: 16},
			Edge{From: 7, To: 15},
			Edge{From: 3, To: 8},
			Edge{From: 4, To: 8},
			Edge{From: 8, To: 10},
			Edge{From: 8, To: 11},
			Edge{From: 10, To: 13},
			Edge{From: 11, To: 13},
			Edge{From: 13, To: 14},
			Edge{From: 13, To: 15},
			Edge{From: 15, To: 16},
		)

		for _, subject := range subjects {
			switch subject.Name {
			case SUBJECT_ONE_NAME:
				err := c.BulkCreateTechTreeForSubject(CreateSubtopicBulkRequest{
					SubjectID: subject.ID,
					Subtopics: subjectOneSubtopics,
					Edges:     subjectOneEdges,
				}, subject.UserID)
				if err != nil {
					return err
				}
			case SUBJECT_TWO_NAME:
				err := c.BulkCreateTechTreeForSubject(CreateSubtopicBulkRequest{
					SubjectID: subject.ID,
					Subtopics: subjectTwoSubtopics,
					Edges:     subjectTwoEdges,
				}, subject.UserID)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return err
}
