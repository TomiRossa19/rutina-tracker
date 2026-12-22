package utils

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/models"
	"strings"
)

// Conversión de Model a Response
func ConvertExerciseModelToResponse(exercise models.Exercise) dto.ExerciseResponse {
	return dto.ExerciseResponse{
		ID:              exercise.ID.Hex(),
		Nombre:          exercise.Nombre,
		Descripcion:     exercise.Descripcion,
		GrupoMuscular:   exercise.GrupoMuscular,
		Categoria:       exercise.Categoria,
		NivelDificultad: exercise.NivelDificultad,
		ImagenVideo:     exercise.ImagenVideo,
		Instrucciones:   exercise.Instrucciones,
		IDUsuario:       exercise.IDUsuario,
	}
}

// Conversión de Request a Model
func ConvertExerciseRequestToModel(exercise dto.ExerciseRequest) models.Exercise {
	return models.Exercise{
		Nombre:          exercise.Nombre,
		Descripcion:     exercise.Descripcion,
		GrupoMuscular:   exercise.GrupoMuscular,
		Categoria:       exercise.Categoria,
		NivelDificultad: exercise.NivelDificultad,
		ImagenVideo:     exercise.ImagenVideo,
		Instrucciones:   exercise.Instrucciones,
	}
}

// Función para filtrar ejercicios según SearchExerciseRequest
func MatchesExerciseSearch(exercise models.Exercise, search dto.SearchExerciseRequest) bool {
	if search.Nombre != "" && !strings.Contains(strings.ToLower(exercise.Nombre), strings.ToLower(search.Nombre)) {
		return false
	}

	if search.GrupoMuscular != "" && !strings.Contains(strings.ToLower(exercise.GrupoMuscular), strings.ToLower(search.GrupoMuscular)) {
		return false
	}

	if search.Categoria != "" && !strings.Contains(strings.ToLower(exercise.Categoria), strings.ToLower(search.Categoria)) {
		return false
	}

	return true
}
