package dto

import "time"

type UserRequest struct {
	NombreUsuario   string    `json:"nombre_usuario" binding:"required"`
	Email           string    `json:"email" binding:"required,email"`
	FechaNacimiento time.Time `json:"fecha_nacimiento"`

	// Datos físicos
	Peso             float64 `json:"peso" binding:"required,min=0"`        // en kg
	Altura           float64 `json:"altura" binding:"required,min=0"`      // en cm
	NivelExperiencia string  `json:"nivel_experiencia" binding:"required"` // principiante, intermedio, avanzado

	// Objetivos de fitness
	Objetivo string `json:"objetivo" binding:"required"` // perder peso, ganar músculo, mantenerse
}

type UserResponse struct {
	ID              string    `json:"id"`
	NombreUsuario   string    `json:"nombre_usuario"`
	Email           string    `json:"email"`
	FechaNacimiento time.Time `json:"fecha_nacimiento"`

	// Datos físicos
	Peso             float64 `json:"peso"`
	Altura           float64 `json:"altura"`
	NivelExperiencia string  `json:"nivel_experiencia"`

	// Objetivos de fitness
	Objetivo string `json:"objetivo"`

	Rol string `json:"rol"`
}

type SearchUserRequest struct {
	Nombre string `form:"nombre"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}
