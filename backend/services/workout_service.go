package services

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/repositories"
	"REC_CODERS/backend/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WorkoutServiceInterface interface {
	GetWorkoutsByUser(userID primitive.ObjectID) ([]dto.WorkoutResponse, error)
}

type WorkoutService struct {
	repository repositories.WorkoutRepositoryInterface
}

func NewWorkoutService(repository repositories.WorkoutRepositoryInterface) *WorkoutService {
	return &WorkoutService{repository: repository}
}

func (service *WorkoutService) GetWorkoutsByUser(userID primitive.ObjectID) ([]dto.WorkoutResponse, error) {
	workouts, err := service.repository.ObtenerWorkoutsPorUsuario(userID.Hex())
	if err != nil {
		return nil, err
	}

	var results []dto.WorkoutResponse
	for _, w := range workouts {
		results = append(results, utils.ConvertWorkoutModelToResponse(w))
	}
	return results, nil
}
