package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type QRToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	BookingID primitive.ObjectID `bson:"booking_id"`
	Token     string             `bson:"token"`
	ExpiresAt int64              `bson:"expires_at"`
	Used      bool               `bson:"used"`
}
