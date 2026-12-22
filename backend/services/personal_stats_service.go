package services

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/repositories"
	"time"
)

type PersonalStatsServiceInterface interface {
	GetPersonalStats(userID string) (dto.PersonalStatsResponse, error)
}

type PersonalStatsService struct {
	workoutRepo  repositories.WorkoutRepositoryInterface
	exerciseRepo repositories.ExerciseRepositoryInterface
}

func NewPersonalStatsService(workoutRepo repositories.WorkoutRepositoryInterface, exerciseRepo repositories.ExerciseRepositoryInterface) *PersonalStatsService {
	return &PersonalStatsService{
		workoutRepo:  workoutRepo,
		exerciseRepo: exerciseRepo,
	}
}

func (s *PersonalStatsService) GetPersonalStats(userID string) (dto.PersonalStatsResponse, error) {
	stats := dto.PersonalStatsResponse{
		ProgresoEjercicios: make(map[string][]dto.ExerciseProgress),
	}

	workouts, err := s.workoutRepo.ObtenerWorkoutsPorUsuario(userID)
	if err != nil {
		return stats, err
	}

	if len(workouts) == 0 {
		return stats, nil
	}

	// 1️⃣ Frecuencia de entrenamiento (promedio por semana)
	var totalRutinas int
	var minDate, maxDate time.Time
	for i, w := range workouts {
		totalRutinas += len(w.RutinasRealizadas)
		for _, r := range w.RutinasRealizadas {
			if i == 0 || r.FechaRealizacion.Before(minDate) {
				minDate = r.FechaRealizacion
			}
			if i == 0 || r.FechaRealizacion.After(maxDate) {
				maxDate = r.FechaRealizacion
			}
		}
	}
	weeks := maxDate.Sub(minDate).Hours() / (24 * 7)
	if weeks == 0 {
		weeks = 1
	}
	stats.FrecuenciaPorSemana = float64(totalRutinas) / weeks

	// 2️⃣ Rutinas más utilizadas
	rutinaCount := make(map[string]int)
	for _, w := range workouts {
		for _, r := range w.RutinasRealizadas {
			rutinaCount[r.Rutina.Nombre]++
		}
	}
	stats.RutinasPopulares = topN(rutinaCount, 3)

	// 3️⃣ Progreso en el tiempo (desde siempre)
	for _, w := range workouts {
		for _, r := range w.RutinasRealizadas {
			for _, e := range r.Rutina.Ejercicios {

				// 1. Intentar obtener el ejercicio por su ID
				exercise, err := s.exerciseRepo.ObtenerEjercicioPorID(e.IDEjercicio)

				// 2. SOLO si el ejercicio existe (err == nil), lo agregamos al mapa
				if err == nil {
					name := exercise.Nombre // Usamos el nombre real
					stats.ProgresoEjercicios[name] = append(stats.ProgresoEjercicios[name], dto.ExerciseProgress{
						Fecha: r.FechaRealizacion,
						Peso:  e.Peso,
					})
				}
				// 3. Si hay un error (ejercicio no encontrado), simplemente lo ignoramos
				// y no se agrega al mapa.
			}
		}
	}

	return stats, nil
}
