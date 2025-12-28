package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Slot struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ServiceID primitive.ObjectID `bson:"service_id"`
	Date      string             `bson:"date"`       // YYYY-MM-DD
	StartTime string             `bson:"start_time"` // HH:MM
	EndTime   string             `bson:"end_time"`
	Capacity  int                `bson:"capacity"`
}
