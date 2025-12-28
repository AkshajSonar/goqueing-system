package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type CheckIn struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	BookingID primitive.ObjectID `bson:"booking_id"`
	CheckedAt int64              `bson:"checked_at"`
}
