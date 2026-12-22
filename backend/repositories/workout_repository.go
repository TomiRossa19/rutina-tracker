package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type WorkoutRepositoryInterface interface {
	CrearWorkout(workout models.Workout) (*mongo.InsertOneResult, error)
	ObtenerWorkoutsPorUsuario(idUsuario string) ([]models.Workout, error)
	ObtenerWorkoutsPorFecha(idUsuario string, fecha time.Time) ([]models.Workout, error)
	EliminarWorkoutsPorUsuario(idUsuario string) (*mongo.DeleteResult, error)
	ObtenerTodosWorkouts() ([]models.Workout, error)
	AgregarRutinaAlWorkout(userID primitive.ObjectID, rutina models.RoutineInWorkout) error
}

type WorkoutRepository struct {
	db database.DB
}

func NewWorkoutRepository(db database.DB) *WorkoutRepository {
	return &WorkoutRepository{db: db}
}

func (r *WorkoutRepository) CrearWorkout(workout models.Workout) (*mongo.InsertOneResult, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("workouts")
	return collection.InsertOne(context.TODO(), workout)
}

func (r *WorkoutRepository) ObtenerWorkoutsPorUsuario(idUsuario string) ([]models.Workout, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("workouts")

	oid, err := primitive.ObjectIDFromHex(idUsuario)
	if err != nil {
		return nil, err
	}

	cursor, err := collection.Find(context.TODO(), bson.M{"id_usuario": oid})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var workouts []models.Workout
	for cursor.Next(context.Background()) {
		var w models.Workout
		if err := cursor.Decode(&w); err != nil {
			continue
		}
		workouts = append(workouts, w)
	}
	return workouts, nil
}

func (r *WorkoutRepository) ObtenerWorkoutsPorFecha(idUsuario string, fecha time.Time) ([]models.Workout, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("workouts")

	oid, err := primitive.ObjectIDFromHex(idUsuario)
	if err != nil {
		return nil, err
	}

	filtro := bson.M{
		"id_usuario": oid,
		"rutinas_realizadas.fecha_realizacion": bson.M{
			"$gte": fecha.Truncate(24 * time.Hour),
			"$lt":  fecha.Add(24 * time.Hour),
		},
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var workouts []models.Workout
	for cursor.Next(context.Background()) {
		var w models.Workout
		if err := cursor.Decode(&w); err != nil {
			continue
		}
		workouts = append(workouts, w)
	}
	return workouts, nil
}

func (r *WorkoutRepository) EliminarWorkoutsPorUsuario(idUsuario string) (*mongo.DeleteResult, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("workouts")

	oid, err := primitive.ObjectIDFromHex(idUsuario)
	if err != nil {
		return nil, err
	}

	result, err := collection.DeleteMany(context.TODO(), bson.M{"id_usuario": oid})
	if err != nil {
		return nil, err
	}
	if result.DeletedCount == 0 {
		return nil, errors.New("no se encontraron workouts para eliminar")
	}
	return result, nil
}

func (r *WorkoutRepository) ObtenerTodosWorkouts() ([]models.Workout, error) {
	collection := r.db.GetClient().Database("rec_coders").Collection("workouts")

	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var workouts []models.Workout
	for cursor.Next(context.Background()) {
		var w models.Workout
		if err := cursor.Decode(&w); err != nil {
			continue
		}
		workouts = append(workouts, w)
	}
	return workouts, nil
}

func (repository WorkoutRepository) AgregarRutinaAlWorkout(userID primitive.ObjectID, rutina models.RoutineInWorkout) error {
	collection := repository.db.GetClient().Database("rec_coders").Collection("workouts")

	filter := bson.M{"id_usuario": userID}
	update := bson.M{"$push": bson.M{"rutinas_realizadas": rutina}}

	_, err := collection.UpdateOne(context.TODO(), filter, update)
	return err
}
