package utils

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/models"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Conversión de Model a Response
func ConvertRoutineModelToResponse(routine models.Routine) dto.RoutineResponse {
	return dto.RoutineResponse{
		ID:          routine.ID.Hex(),
		Nombre:      routine.Nombre,
		Descripcion: routine.Descripcion,
		Ejercicios:  convertExercisesInRoutineToDTO(routine.Ejercicios),
	}
}

// Conversión de Request a Model
func ConvertRoutineRequestToModel(routine dto.RoutineRequest, userID primitive.ObjectID) models.Routine {
	return models.Routine{
		Nombre:      routine.Nombre,
		Descripcion: routine.Descripcion,
		Ejercicios:  convertDTOToExercisesInRoutine(routine.Ejercicios),
		IDUsuario:   userID,
	}
}

// Conversión de []models.ExerciseInRoutine -> []dto.ExerciseInRoutineDTO
func convertExercisesInRoutineToDTO(exercises []models.ExerciseInRoutine) []dto.ExerciseInRoutineDTO {
	var result []dto.ExerciseInRoutineDTO
	for _, e := range exercises {
		result = append(result, dto.ExerciseInRoutineDTO{
			IDEjercicio:  e.IDEjercicio,
			Nombre:       e.Nombre,
			Series:       e.Series,
			Repeticiones: e.Repeticiones,
			Peso:         e.Peso,
		})
	}
	return result
}

// Conversión de []dto.ExerciseInRoutineDTO -> []models.ExerciseInRoutine
func convertDTOToExercisesInRoutine(exercises []dto.ExerciseInRoutineDTO) []models.ExerciseInRoutine {
	var result []models.ExerciseInRoutine
	for _, e := range exercises {
		result = append(result, models.ExerciseInRoutine{
			IDEjercicio:  e.IDEjercicio,
			Nombre:       e.Nombre,
			Series:       e.Series,
			Repeticiones: e.Repeticiones,
			Peso:         e.Peso,
		})
	}
	return result
}

// Función para filtrar rutinas según un SearchRoutineRequest
func MatchesRoutineSearch(routine models.Routine, search dto.SearchRoutineRequest) bool {
	if search.Nombre != "" && !strings.Contains(strings.ToLower(routine.Nombre), strings.ToLower(search.Nombre)) {
		return false
	}
	return true
}
