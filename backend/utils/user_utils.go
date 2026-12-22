package utils

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/models"
	"strings"
)

// Model → Response
func ConvertUserModelToResponse(user models.User) dto.UserResponse {
	return dto.UserResponse{
		ID:              user.ID.Hex(),
		NombreUsuario:   user.NombreUsuario,
		Email:           user.Email,
		FechaNacimiento: user.FechaNacimiento,
		Peso:            user.Peso,
		Altura:          user.Altura,
		NivelExperiencia: user.NivelExperiencia,
		Objetivo:        user.Objetivo,
		Rol: 						 user.Rol,
	}
}

// Request → Model
func ConvertUserRequestToModel(user dto.UserRequest) models.User {
	return models.User{
		NombreUsuario:   user.NombreUsuario,
		Email:           user.Email,
		FechaNacimiento: user.FechaNacimiento,
		Peso:            user.Peso,
		Altura:          user.Altura,
		NivelExperiencia: user.NivelExperiencia,
		Objetivo:        user.Objetivo,
	}
}

// Función de búsqueda
func MatchesUserSearch(user models.User, search dto.SearchUserRequest) bool {
	if search.Nombre != "" && !strings.Contains(strings.ToLower(user.NombreUsuario), strings.ToLower(search.Nombre)) {
		return false
	}
	return true
}
