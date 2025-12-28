package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	GoogleID  string             `bson:"google_id"`
	Name      string             `bson:"name"`
	Email     string             `bson:"email"`
	Avatar    string             `bson:"avatar"`
	CreatedAt int64              `bson:"created_at"`
}
