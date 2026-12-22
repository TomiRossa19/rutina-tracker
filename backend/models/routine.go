package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type ExerciseInRoutine struct {
	IDEjercicio  string `bson:"id_ejercicio"` // referencia al Exercise.ID
	Nombre       string `bson:"nombre"`
	Series       int    `bson:"series"`
	Repeticiones int    `bson:"repeticiones"`
	Peso         int    `bson:"peso"` // en kg
}

type Routine struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty"`
	Nombre      string              `bson:"nombre"`
	Descripcion string              `bson:"descripcion"`
	Ejercicios  []ExerciseInRoutine `bson:"ejercicios"` // array de ejercicios con sus parámetros
	IDUsuario   primitive.ObjectID  `bson:"idUsuario"`
}
