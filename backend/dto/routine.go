package dto

type ExerciseInRoutineDTO struct {
	IDEjercicio  string `json:"idEjercicio"` // referencia al Exercise.ID
	Nombre       string `json:"nombre"`
	Series       int    `json:"series"`
	Repeticiones int    `json:"repeticiones"`
	Peso         int    `json:"peso"` // en kg
}

type RoutineRequest struct {
	Nombre      string                 `json:"nombre" binding:"required"`
	Descripcion string                 `json:"descripcion"`
	Ejercicios  []ExerciseInRoutineDTO `json:"ejercicios"` // array de ejercicios con sus parámetros
}

type RoutineResponse struct {
	ID          string                 `json:"id"`
	Nombre      string                 `json:"nombre"`
	Descripcion string                 `json:"descripcion"`
	Ejercicios  []ExerciseInRoutineDTO `json:"ejercicios"` // array de ejercicios con sus parámetros
}

// DTO para búsqueda de rutinas con filtro opcional por nombre
type SearchRoutineRequest struct {
	Nombre string `form:"nombre"`
}
