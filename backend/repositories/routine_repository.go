package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoutineRepositoryInterface interface {
	ObtenerRutinas(nombre string) ([]models.Routine, error)
	ObtenerRutinaPorID(id string) (models.Routine, error)
	InsertarRutina(rutina models.Routine) (*mongo.InsertOneResult, error)
	ModificarRutina(rutina models.Routine) (*mongo.UpdateResult, error)
	EliminarRutina(id primitive.ObjectID) (*mongo.DeleteResult, error)
	ObtenerRutinasPorUsuario(userID primitive.ObjectID) ([]models.Routine, error)
}

type RoutineRepository struct {
	db database.DB
}

func NewRoutineRepository(db database.DB) *RoutineRepository {
	return &RoutineRepository{
		db: db,
	}
}

// Obtener todas las rutinas, con filtro opcional por nombre
func (repository RoutineRepository) ObtenerRutinas(nombre string) ([]models.Routine, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")

	filtro := bson.M{}
	if nombre != "" {
		filtro["nombre"] = bson.M{"$regex": nombre, "$options": "i"}
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var rutinas []models.Routine
	for cursor.Next(context.Background()) {
		var rutina models.Routine
		if err := cursor.Decode(&rutina); err != nil {
			continue
		}
		rutinas = append(rutinas, rutina)
	}

	return rutinas, nil
}

func (repository RoutineRepository) ObtenerRutinaPorID(id string) (models.Routine, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Routine{}, err
	}

	filtro := bson.M{"_id": objectID}
	var rutina models.Routine

	err = collection.FindOne(context.TODO(), filtro).Decode(&rutina)
	return rutina, err
}

func (repository RoutineRepository) InsertarRutina(rutina models.Routine) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")
	resultado, err := collection.InsertOne(context.TODO(), rutina)
	return resultado, err
}

func (repository RoutineRepository) ModificarRutina(rutina models.Routine) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")

	filtro := bson.M{"_id": rutina.ID}
	actualizacion := bson.M{"$set": bson.M{
		"nombre":      rutina.Nombre,
		"descripcion": rutina.Descripcion,
		"ejercicios":  rutina.Ejercicios, // array completo con los ExerciseInRoutine
	}}

	resultado, err := collection.UpdateOne(context.TODO(), filtro, actualizacion)
	return resultado, err
}

func (repository RoutineRepository) EliminarRutina(id primitive.ObjectID) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")

	filtro := bson.M{"_id": id}
	resultado, err := collection.DeleteOne(context.TODO(), filtro)
	return resultado, err
}

func (repository RoutineRepository) ObtenerRutinasPorUsuario(userID primitive.ObjectID) ([]models.Routine, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("routines")

	filter := bson.M{"idUsuario": userID}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var routines []models.Routine
	if err = cursor.All(context.TODO(), &routines); err != nil {
		return nil, err
	}

	return routines, nil
}
