package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type LogRepository struct {
	db database.DB
}

func NewLogRepository(db database.DB) *LogRepository {
	return &LogRepository{
		db: db,
	}
}

func (r *LogRepository) SaveLog(message string) error {
	logEntry := models.Log{
		Mensaje:   message,
		Timestamp: time.Now(),
	}

	collection := r.db.GetClient().Database("rec_coders").Collection("logs")
	_, err := collection.InsertOne(context.TODO(), logEntry)
	return err
}

func (r *LogRepository) GetAllLogs() ([]models.Log, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("logs")

	var logs []models.Log
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	if err := cursor.All(context.TODO(), &logs); err != nil {
		return nil, err
	}
	return logs, nil
}
