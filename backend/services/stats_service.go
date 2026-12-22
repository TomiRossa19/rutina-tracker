package services

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/repositories"
	"sort"
)

type StatsServiceInterface interface {
	GetGlobalStats() (dto.GlobalStatsResponse, error)
}

type StatsService struct {
	userRepo     repositories.UserRepositoryInterface
	workoutRepo  repositories.WorkoutRepositoryInterface
	exerciseRepo repositories.ExerciseRepositoryInterface
}

func NewStatsService(
	userRepo repositories.UserRepositoryInterface,
	workoutRepo repositories.WorkoutRepositoryInterface,
	exerciseRepo repositories.ExerciseRepositoryInterface,
) *StatsService {
	return &StatsService{
		userRepo:     userRepo,
		workoutRepo:  workoutRepo,
		exerciseRepo: exerciseRepo,
	}
}

func (s *StatsService) GetGlobalStats() (dto.GlobalStatsResponse, error) {
	stats := dto.GlobalStatsResponse{}

	// 🔹 Total de usuarios
	users, err := s.userRepo.ObtenerUsuarios("")
	if err != nil {
		return stats, err
	}
	stats.TotalUsuarios = len(users)

	// 🔹 Ejercicios más usados
	workouts, err := s.workoutRepo.ObtenerTodosWorkouts()
	if err != nil {
		return stats, err
	}

	ejercicioCount := make(map[string]int)

	for _, workout := range workouts {
		for _, r := range workout.RutinasRealizadas {
			for _, e := range r.Rutina.Ejercicios {
				ejercicioCount[e.IDEjercicio]++
			}
		}
	}

	// 🔹 Convertir los IDs más populares a nombres
	topEjercicioIDs := topN(ejercicioCount, 3)
	topEjercicioNombres := []string{}

	for _, id := range topEjercicioIDs {
		exercise, err := s.exerciseRepo.ObtenerEjercicioPorID(id)
		if err == nil {
			topEjercicioNombres = append(topEjercicioNombres, exercise.Nombre)
		}
	}

	stats.EjerciciosPopulares = topEjercicioNombres

	return stats, nil
}

// 🔹 Función auxiliar
func topN(m map[string]int, n int) []string {
	type kv struct {
		Key   string
		Value int
	}
	var sorted []kv
	for k, v := range m {
		sorted = append(sorted, kv{k, v})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	var top []string
	for i := 0; i < len(sorted) && i < n; i++ {
		top = append(top, sorted[i].Key)
	}
	return top
}
