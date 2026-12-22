package utils

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/models"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ---------------------------
// Model -> DTO
// ---------------------------
func ConvertWorkoutModelToResponse(workout models.Workout) dto.WorkoutResponse {
	var rutinas []dto.RoutineInWorkoutDTO
	for _, r := range workout.RutinasRealizadas {
		rutinas = append(rutinas, ConvertRoutineInWorkoutModelToDTO(r))
	}

	return dto.WorkoutResponse{
		ID:                workout.ID.Hex(), // <-- agregá esta línea
		IDUsuario:         workout.IDUsuario.Hex(),
		RutinasRealizadas: rutinas,
	}
}

func ConvertRoutineInWorkoutModelToDTO(r models.RoutineInWorkout) dto.RoutineInWorkoutDTO {
	return dto.RoutineInWorkoutDTO{
		IDRutina:         r.Rutina.ID.Hex(), // primitive.ObjectID -> string
		NombreRutina:     r.Rutina.Nombre,
		FechaRealizacion: r.FechaRealizacion,
	}
}

// ---------------------------
// DTO -> Model
// ---------------------------
func ConvertWorkoutRequestToModel(workout dto.WorkoutRequest) models.Workout {
	var rutinas []models.RoutineInWorkout
	for _, r := range workout.RutinasRealizadas {
		rutinas = append(rutinas, ConvertRoutineInWorkoutDTOToModel(r))
	}

	// Convertir string IDUsuario a primitive.ObjectID
	idUsuario, _ := primitive.ObjectIDFromHex(workout.IDUsuario)

	return models.Workout{
		IDUsuario:         idUsuario,
		RutinasRealizadas: rutinas,
	}
}

func ConvertRoutineInWorkoutDTOToModel(r dto.RoutineInWorkoutDTO) models.RoutineInWorkout {
	idRutina, _ := primitive.ObjectIDFromHex(r.IDRutina)

	return models.RoutineInWorkout{
		Rutina: models.Routine{
			ID:     idRutina,
			Nombre: r.NombreRutina,
		},
		FechaRealizacion: r.FechaRealizacion,
	}
}

// ---------------------------
// Función de búsqueda
// ---------------------------
func MatchesWorkoutSearch(workout models.Workout, search dto.SearchWorkoutRequest) bool {
	// Comparar IDUsuario
	if search.IDUsuario != "" {
		idUsuario, err := primitive.ObjectIDFromHex(search.IDUsuario)
		if err != nil || workout.IDUsuario != idUsuario {
			return false
		}
	}

	// Comparar fecha
	if !search.Fecha.IsZero() {
		found := false
		for _, r := range workout.RutinasRealizadas {
			if sameDay(r.FechaRealizacion, search.Fecha) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// Helper para comparar fechas ignorando horas
func sameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
