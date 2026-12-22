package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type SessionRepositoryInterface interface {
	CrearSesion(session models.Session) (*mongo.InsertOneResult, error)
	ObtenerSesionPorToken(token string) (models.Session, error)
	EliminarSesionPorToken(token string) (*mongo.DeleteResult, error)
	EliminarSesionesPorUsuario(userID primitive.ObjectID) (*mongo.DeleteResult, error)
}

type SessionRepository struct {
	db database.DB
}

func NewSessionRepository(db database.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (repository SessionRepository) CrearSesion(session models.Session) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("sessions")
	// seteamos fecha de creación si no viene
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	return collection.InsertOne(context.TODO(), session)
}

func (repository SessionRepository) ObtenerSesionPorToken(token string) (models.Session, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("sessions")

	filtro := bson.M{"token": token}
	var session models.Session
	err := collection.FindOne(context.TODO(), filtro).Decode(&session)
	return session, err
}

func (repository SessionRepository) EliminarSesionPorToken(token string) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("sessions")
	filtro := bson.M{"token": token}
	return collection.DeleteOne(context.TODO(), filtro)
}

func (repository SessionRepository) EliminarSesionesPorUsuario(userID primitive.ObjectID) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("sessions")
	filtro := bson.M{"user_id": userID}
	return collection.DeleteMany(context.TODO(), filtro)
}
