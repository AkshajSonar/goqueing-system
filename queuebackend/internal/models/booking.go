package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Booking struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	ServiceID primitive.ObjectID `bson:"service_id"`
	SlotID    primitive.ObjectID `bson:"slot_id"`
	Status    string             `bson:"status"` // BOOKED, CHECKED_IN, MISSED
	CreatedAt int64              `bson:"created_at"`
}
