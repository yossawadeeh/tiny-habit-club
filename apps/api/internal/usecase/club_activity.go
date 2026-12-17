package usecase

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
)

// addActivity writes the feed item a club change makes and returns the stream
// event that names it (activityId), so open feeds fetch it by id. Call it
// inside ClubEventLog.Record's change, after the change itself: the item and
// the change commit together, under the club's lock (task 021, 022).
func addActivity(ctx context.Context, acts repository.ActivityRepository, clubID, actorID uint, activityType, streamType string,
	data *models.ActivityData, at time.Time) (*StreamChange, error) {
	a := &models.Activity{ClubID: clubID, ActorID: actorID, Type: activityType, CreatedAt: at}
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		a.Data = b
	}
	if err := acts.Create(ctx, a); err != nil {
		return nil, err
	}
	return &StreamChange{Type: streamType, ActorID: actorID,
		Fields: map[string]string{"activityId": strconv.FormatUint(uint64(a.ID), 10)}}, nil
}
