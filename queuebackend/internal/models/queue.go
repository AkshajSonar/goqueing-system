package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type QueueItem struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ServiceID primitive.ObjectID `bson:"service_id"`
	BookingID primitive.ObjectID `bson:"booking_id"`
	Position  int                `bson:"position"`
}
