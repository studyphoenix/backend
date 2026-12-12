package util

import (
	"github.com/TwiN/logr"
	"github.com/studyphoenix/backend/model"
)

// Print statistics about the instance
func PrintStats(db *model.DBConnector) {
	stats, err := db.GetStats()
	if err != nil {
		logr.Debugf("Failed to get instance stats with error %v", err)
	} else {
		logr.Debugf(
			"\n\nStatistics\n--------------\n  Users: %d\n  Subjects: %d\n  Subtopics: %d\n  Assets: %d\n  Chats: %d\n  Messages: %d\n  Log Events: %d\n--------------\n\n",
			stats.UserCount, stats.SubjectCount, stats.SubtopicCount, stats.AssetCount, stats.ChatCount, stats.ChatMessageCount, stats.LogEvents)
	}
}
