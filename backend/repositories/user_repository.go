package repositories

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepositoryInterface interface {
	ObtenerUsuarios(nombre string) ([]models.User, error)
	ObtenerUsuarioPorID(id string) (models.User, error)
	ObtenerUsuarioPorEmail(email string) (models.User, error)
	ObtenerUsuarioPorUsername(username string) (models.User, error) // 🔹 agregado
	InsertarUsuario(user models.User) (*mongo.InsertOneResult, error)
	ModificarUsuario(user models.User) (*mongo.UpdateResult, error)
	EliminarUsuario(id primitive.ObjectID) (*mongo.DeleteResult, error)
}

type UserRepository struct {
	db database.DB
}

func NewUserRepository(db database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Obtener todos los usuarios, con filtro opcional por nombre de usuario
func (repository UserRepository) ObtenerUsuarios(nombre string) ([]models.User, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")

	filtro := bson.M{}
	if nombre != "" {
		filtro["nombre_usuario"] = bson.M{"$regex": nombre, "$options": "i"}
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var usuarios []models.User
	for cursor.Next(context.Background()) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			continue
		}
		usuarios = append(usuarios, user)
	}

	return usuarios, nil
}

// Obtener un usuario por su ID
func (repository UserRepository) ObtenerUsuarioPorID(id string) (models.User, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.User{}, err
	}

	filtro := bson.M{"_id": objectID}
	var user models.User

	err = collection.FindOne(context.TODO(), filtro).Decode(&user)
	return user, err
}

// 🔹 Obtener usuario por email
func (repository UserRepository) ObtenerUsuarioPorEmail(email string) (models.User, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")

	filtro := bson.M{"email": email}
	var user models.User

	err := collection.FindOne(context.TODO(), filtro).Decode(&user)
	return user, err
}

// 🔹 Obtener usuario por username
func (repository UserRepository) ObtenerUsuarioPorUsername(username string) (models.User, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")

	filtro := bson.M{"nombre_usuario": username}
	var user models.User

	err := collection.FindOne(context.TODO(), filtro).Decode(&user)
	return user, err
}

// Insertar un nuevo usuario
func (repository UserRepository) InsertarUsuario(user models.User) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")
	resultado, err := collection.InsertOne(context.TODO(), user)
	return resultado, err
}

// Modificar usuario existente
func (repository UserRepository) ModificarUsuario(user models.User) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")

	filtro := bson.M{"_id": user.ID}
	actualizacion := bson.M{"$set": bson.M{
		"nombre_usuario":    user.NombreUsuario,
		"email":             user.Email,
		"fecha_nacimiento":  user.FechaNacimiento,
		"peso":              user.Peso,
		"altura":            user.Altura,
		"nivel_experiencia": user.NivelExperiencia,
		"objetivo":          user.Objetivo,
		"password":          user.Password, // 🔹 agregar si se modifica contraseña
	}}

	resultado, err := collection.UpdateOne(context.TODO(), filtro, actualizacion)
	return resultado, err
}

// Eliminar usuario por ID
func (repository UserRepository) EliminarUsuario(id primitive.ObjectID) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("rec_coders").Collection("users")

	filtro := bson.M{"_id": id}
	resultado, err := collection.DeleteOne(context.TODO(), filtro)
	return resultado, err
}
