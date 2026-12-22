package dto

import "time"

type GlobalStatsResponse struct {
	TotalUsuarios       int      `json:"total_usuarios"`
	EjerciciosPopulares []string `json:"ejercicios_populares"`
}

type PersonalStatsResponse struct {
	FrecuenciaPorSemana float64                       `json:"frecuencia_por_semana"`
	RutinasPopulares    []string                      `json:"rutinas_populares"`
	ProgresoEjercicios  map[string][]ExerciseProgress `json:"progreso_ejercicios"` // IDEjercicio -> historial de pesos
}

type ExerciseProgress struct {
	Fecha time.Time `json:"fecha"`
	Peso  int       `json:"peso"`
}
