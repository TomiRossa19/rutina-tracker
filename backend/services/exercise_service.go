package services

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/repositories"
	"REC_CODERS/backend/utils"
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ExerciseServiceInterface interface {
	CreateExercise(exercise dto.ExerciseRequest, userID string) (dto.ExerciseResponse, error)
	GetExerciseByID(id string) (dto.ExerciseResponse, error)
	UpdateExercise(id string, exercise dto.ExerciseRequest) (dto.ExerciseResponse, error)
	DeleteExercise(id string) error
	SearchExercises(search dto.SearchExerciseRequest) ([]dto.ExerciseResponse, error)
}

type ExerciseService struct {
	repository repositories.ExerciseRepositoryInterface
}

func NewExerciseService(repository repositories.ExerciseRepositoryInterface) *ExerciseService {
	return &ExerciseService{repository: repository}
}

func (service *ExerciseService) CreateExercise(exercise dto.ExerciseRequest, userID string) (dto.ExerciseResponse, error) {
	modelExercise := utils.ConvertExerciseRequestToModel(exercise)

	// Asignar el ID del usuario al modelo antes de insertarlo
	modelExercise.IDUsuario = userID

	result, err := service.repository.InsertarEjercicio(modelExercise)
	if err != nil {
		return dto.ExerciseResponse{}, err
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		modelExercise.ID = oid
		return utils.ConvertExerciseModelToResponse(modelExercise), nil
	}

	return dto.ExerciseResponse{}, errors.New("error al obtener ID del ejercicio insertado")
}

func (service *ExerciseService) GetExerciseByID(id string) (dto.ExerciseResponse, error) {
	exercise, err := service.repository.ObtenerEjercicioPorID(id)
	if err != nil {
		return dto.ExerciseResponse{}, errors.New("ejercicio no encontrado")
	}

	return utils.ConvertExerciseModelToResponse(exercise), nil
}

func (service *ExerciseService) UpdateExercise(id string, exercise dto.ExerciseRequest) (dto.ExerciseResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return dto.ExerciseResponse{}, errors.New("ID inválido")
	}

	modelExercise := utils.ConvertExerciseRequestToModel(exercise)
	modelExercise.ID = objectID

	_, err = service.repository.ModificarEjercicio(modelExercise)
	if err != nil {
		return dto.ExerciseResponse{}, err
	}

	return utils.ConvertExerciseModelToResponse(modelExercise), nil
}

func (service *ExerciseService) DeleteExercise(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID inválido")
	}

	_, err = service.repository.EliminarEjercicio(objectID)
	return err
}

func (service *ExerciseService) SearchExercises(search dto.SearchExerciseRequest) ([]dto.ExerciseResponse, error) {
	exercises, err := service.repository.ObtenerEjercicios(search.Nombre, search.GrupoMuscular, search.Categoria)
	if err != nil {
		return nil, err
	}

	var results []dto.ExerciseResponse
	for _, exercise := range exercises {
		if utils.MatchesExerciseSearch(exercise, search) {
			results = append(results, utils.ConvertExerciseModelToResponse(exercise))
		}
	}

	return results, nil
}
