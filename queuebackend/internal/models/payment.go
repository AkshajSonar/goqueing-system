package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Payment struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	BookingID primitive.ObjectID `bson:"booking_id"`
	Amount    int                `bson:"amount"`
	Status    string             `bson:"status"` // SUCCESS
	PaidAt    int64              `bson:"paid_at"`
}
