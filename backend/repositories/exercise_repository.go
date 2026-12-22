package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ExerciseRepositoryInterface interface {
	ObtenerEjercicios(nombre, grupoMuscular, categoria string) ([]models.Exercise, error)
	ObtenerEjercicioPorID(id string) (models.Exercise, error)
	InsertarEjercicio(ejercicio models.Exercise) (*mongo.InsertOneResult, error)
	ModificarEjercicio(ejercicio models.Exercise) (*mongo.UpdateResult, error)
	EliminarEjercicio(id primitive.ObjectID) (*mongo.DeleteResult, error)
}

type ExerciseRepository struct {
	db database.DB
}

func NewExerciseRepository(db database.DB) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

func (repository ExerciseRepository) ObtenerEjercicios(nombre, grupoMuscular, categoria string) ([]models.Exercise, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("exercises")

	filtro := bson.M{}
	if nombre != "" {
		filtro["nombre"] = bson.M{"$regex": nombre, "$options": "i"}
	}
	if grupoMuscular != "" {
		filtro["grupo_muscular"] = bson.M{"$regex": grupoMuscular, "$options": "i"}
	}
	if categoria != "" {
		filtro["categoria"] = bson.M{"$regex": categoria, "$options": "i"}
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var ejercicios []models.Exercise
	for cursor.Next(context.Background()) {
		var ejercicio models.Exercise
		if err := cursor.Decode(&ejercicio); err != nil {
			continue
		}
		ejercicios = append(ejercicios, ejercicio)
	}

	return ejercicios, nil
}

func (repository ExerciseRepository) ObtenerEjercicioPorID(id string) (models.Exercise, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("exercises")

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Exercise{}, err
	}

	filtro := bson.M{"_id": objectID}
	var ejercicio models.Exercise
	err = collection.FindOne(context.TODO(), filtro).Decode(&ejercicio)
	return ejercicio, err
}

func (repository ExerciseRepository) InsertarEjercicio(ejercicio models.Exercise) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("exercises")
	return collection.InsertOne(context.TODO(), ejercicio)
}

func (repository ExerciseRepository) ModificarEjercicio(ejercicio models.Exercise) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("exercises")

	filtro := bson.M{"_id": ejercicio.ID}
	actualizacion := bson.M{"$set": bson.M{
		"nombre":           ejercicio.Nombre,
		"descripcion":      ejercicio.Descripcion,
		"categoria":        ejercicio.Categoria,
		"grupo_muscular":   ejercicio.GrupoMuscular,
		"nivel_dificultad": ejercicio.NivelDificultad,
		"imagen_video":     ejercicio.ImagenVideo,
		"instrucciones":    ejercicio.Instrucciones,
		"id_usuario":       ejercicio.IDUsuario,
	}}

	return collection.UpdateOne(context.TODO(), filtro, actualizacion)
}

func (repository ExerciseRepository) EliminarEjercicio(id primitive.ObjectID) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("exercises")
	filtro := bson.M{"_id": id}
	return collection.DeleteOne(context.TODO(), filtro)
}
