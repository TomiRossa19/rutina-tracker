package models

import "time"

type Log struct {
	ID        string    `bson:"_id,omitempty"`
	Mensaje   string    `bson:"mensaje"`
	Timestamp time.Time `bson:"timestamp"`
}
