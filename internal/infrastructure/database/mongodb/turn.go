package mongodb

import (
	"context"
	"errors"

	"github.com/dnd-campaign/manager/internal/domain/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Zero includes legacy documents which predate optimistic concurrency.
func revisionFilter(filter bson.M, field string, version int64) bson.M {
	if version == 0 {
		filter[field] = bson.M{"$in": bson.A{0, nil}}
	} else {
		filter[field] = version
	}
	return filter
}

func (r *StoryEventRepository) ActionExists(ctx context.Context, campaign, key string) (bool, error) {
	err := r.collection().FindOne(ctx, bson.M{"campaign_id": campaign, "action_key": key}).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err
}

// CommitTurn runs database work only. Never retry a roll, provider call or
// in-memory mutation inside a driver transaction callback.
func (r *StoryEventRepository) CommitTurn(ctx context.Context, version int64, event *models.StoryEvent, writes []func(context.Context) error) error {
	session, err := r.client.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	return mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		if err := session.StartTransaction(); err != nil {
			return err
		}
		defer session.AbortTransaction(sc)
		filter := revisionFilter(bson.M{"campaign_id": event.CampaignID}, "turn_version", version)
		update := bson.M{"$inc": bson.M{"turn_version": 1}}
		if next := event.WorldAfter; next != nil {
			if next.Tick < 1 || next.Tick != event.WorldTick {
				return models.ErrConflict
			}
			filter = revisionFilter(filter, "world.tick", next.Tick-1)
			update["$set"] = bson.M{"world": next}
		}
		res, err := r.client.Database().Collection(string(Campaigns)).UpdateOne(sc, filter, update)
		if err != nil {
			var cmd mongo.CommandError
			if errors.As(err, &cmd) && cmd.HasErrorLabel("TransientTransactionError") {
				return models.ErrConflict
			}
			return err
		}
		if res.MatchedCount != 1 {
			return models.ErrConflict
		}
		active, err := r.sessions.GetActiveSession(sc, event.CampaignID)
		if err != nil {
			return err
		}
		if active == nil || active.SessionID != event.SessionID {
			return models.ErrConflict
		}
		for _, write := range writes {
			if err := write(sc); err != nil {
				return err
			}
		}
		if err := r.AppendEvent(sc, event); err != nil {
			return err
		}
		return session.CommitTransaction(sc)
	})
}

func (r *StoryEventRepository) ActionReceipt(ctx context.Context, campaign, key string) (*models.StoryEvent, error) {
	var event models.StoryEvent
	err := r.collection().FindOne(ctx, bson.M{"campaign_id": campaign, "action_key": key}).Decode(&event)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	return &event, err
}
