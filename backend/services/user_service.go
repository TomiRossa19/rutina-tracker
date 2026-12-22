package services

import (
	"REC_CODERS/backend/auth"
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/repositories"
	"REC_CODERS/backend/utils"
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserServiceInterface interface {
	UpdateUser(userID primitive.ObjectID, user dto.UserRequest) (dto.UserResponse, error)
	ChangePassword(userID primitive.ObjectID, req dto.ChangePasswordRequest) error
	GetUserByID(userID primitive.ObjectID) (dto.UserResponse, error)
	GetAllUsers() ([]dto.UserResponse, error)
}

type UserService struct {
	repository repositories.UserRepositoryInterface
}

func NewUserService(repository repositories.UserRepositoryInterface) *UserService {
	return &UserService{repository: repository}
}

func (service *UserService) UpdateUser(userID primitive.ObjectID, user dto.UserRequest) (dto.UserResponse, error) {
	// Traer usuario actual
	existingUser, err := service.repository.ObtenerUsuarioPorID(userID.Hex())
	if err != nil {
		return dto.UserResponse{}, err
	}

	// Actualizar solo los campos que vienen en el request
	existingUser.NombreUsuario = user.NombreUsuario
	existingUser.Email = user.Email
	existingUser.FechaNacimiento = user.FechaNacimiento
	existingUser.Peso = user.Peso
	existingUser.Altura = user.Altura
	existingUser.NivelExperiencia = user.NivelExperiencia
	existingUser.Objetivo = user.Objetivo

	_, err = service.repository.ModificarUsuario(existingUser)
	if err != nil {
		return dto.UserResponse{}, err
	}

	return utils.ConvertUserModelToResponse(existingUser), nil
}

func (service *UserService) GetUserByID(userID primitive.ObjectID) (dto.UserResponse, error) {
	user, err := service.repository.ObtenerUsuarioPorID(userID.Hex())
	if err != nil {
		return dto.UserResponse{}, errors.New("usuario no encontrado")
	}

	return utils.ConvertUserModelToResponse(user), nil
}

func (service *UserService) ChangePassword(userID primitive.ObjectID, req dto.ChangePasswordRequest) error {
	user, err := service.repository.ObtenerUsuarioPorID(userID.Hex())
	if err != nil {
		return errors.New("usuario no encontrado")
	}

	if !auth.CheckPasswordHash(req.CurrentPassword, user.Password) {
		return errors.New("contraseña actual incorrecta")
	}

	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("error al procesar la nueva contraseña")
	}

	user.Password = hashedPassword

	_, err = service.repository.ModificarUsuario(user)
	if err != nil {
		return errors.New("error al actualizar la contraseña")
	}

	return nil
}

func (service *UserService) GetAllUsers() ([]dto.UserResponse, error) {
	users, err := service.repository.ObtenerUsuarios("")
	if err != nil {
		return nil, err
	}

	var userResponses []dto.UserResponse
	for _, u := range users {
		userResponses = append(userResponses, utils.ConvertUserModelToResponse(u))
	}
	return userResponses, nil
}
