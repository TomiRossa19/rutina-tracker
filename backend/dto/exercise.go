package dto

type ExerciseRequest struct {
	Nombre          string `json:"nombre" binding:"required"`
	Descripcion     string `json:"descripcion"`
	Categoria       string `json:"categoria"`
	GrupoMuscular   string `json:"grupoMuscular"`
	NivelDificultad int    `json:"nivelDificultad"`
	ImagenVideo     string `json:"imagenVideo"`
	Instrucciones   string `json:"instrucciones"`
}

type ExerciseResponse struct {
	ID              string `json:"id"`
	Nombre          string `json:"nombre"`
	Descripcion     string `json:"descripcion"`
	Categoria       string `json:"categoria"`
	GrupoMuscular   string `json:"grupoMuscular"`
	NivelDificultad int    `json:"nivelDificultad"`
	ImagenVideo     string `json:"imagenVideo"`
	Instrucciones   string `json:"instrucciones"`
	IDUsuario       string `json:"idUsuario"`
}

// DTO para búsqueda de ejercicios con filtros opcionales
type SearchExerciseRequest struct {
	Nombre        string `form:"nombre"`
	Categoria     string `form:"categoria"`
	GrupoMuscular string `form:"grupoMuscular"`
}
