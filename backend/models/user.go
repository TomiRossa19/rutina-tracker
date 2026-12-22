package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	NombreUsuario   string             `bson:"nombre_usuario"`
	Email           string             `bson:"email"`
	Password        string             `bson:"password,omitempty"` // hash de la contraseña
	FechaNacimiento time.Time          `bson:"fecha_nacimiento"`

	// Datos físicos
	Peso             float64 `bson:"peso"`              // en kg
	Altura           float64 `bson:"altura"`            // en cm
	NivelExperiencia string  `bson:"nivel_experiencia"` // principiante, intermedio, avanzado

	// Objetivos de fitness
	Objetivo string `bson:"objetivo"` // perder peso, ganar músculo, mantenerse

	// Rol del usuario (Admin / Normal)
	Rol string `bson:"rol"` // para controlar permisos
}
