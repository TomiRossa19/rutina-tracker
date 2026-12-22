package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Workout struct {
	ID                primitive.ObjectID `bson:"_id,omitempty"`
	IDUsuario         primitive.ObjectID `bson:"id_usuario"`
	RutinasRealizadas []RoutineInWorkout `bson:"rutinas_realizadas"`
}

type RoutineInWorkout struct {
	Rutina           Routine   `bson:"rutina"`
	FechaRealizacion time.Time `bson:"fecha_realizacion"` // Fecha y hora de finalización
}
