package dto

import "time"

type RoutineInWorkoutDTO struct {
	IDRutina         string    `json:"id_rutina"`
	NombreRutina     string    `json:"nombre_rutina"`
	FechaRealizacion time.Time `json:"fecha_realizacion"`
}

type WorkoutRequest struct {
	IDUsuario         string                `json:"id_usuario" binding:"required"`
	RutinasRealizadas []RoutineInWorkoutDTO `json:"rutinas_realizadas"`
}

type WorkoutResponse struct {
	ID                string                `json:"id"`
	IDUsuario         string                `json:"id_usuario"`
	RutinasRealizadas []RoutineInWorkoutDTO `json:"rutinas_realizadas"`
}

type SearchWorkoutRequest struct {
	IDUsuario string    `form:"id_usuario"`
	Fecha     time.Time `form:"fecha" time_format:"2006-01-02"` // búsqueda por fecha
}
