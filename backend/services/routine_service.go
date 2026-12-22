package services

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/models"
	"REC_CODERS/backend/repositories"
	"REC_CODERS/backend/utils"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RoutineServiceInterface interface {
	CreateRoutine(userID primitive.ObjectID, routine dto.RoutineRequest) (dto.RoutineResponse, error)
	UpdateRoutine(userID primitive.ObjectID, id string, routine dto.RoutineRequest) (dto.RoutineResponse, error)
	DeleteRoutine(userID primitive.ObjectID, id string) error
	MarkRoutineAsDone(userID primitive.ObjectID, routineID string) (dto.RoutineResponse, error)
	GetRoutinesByUser(userID primitive.ObjectID) ([]dto.RoutineResponse, error)
	GetRoutineByID(userID primitive.ObjectID, routineID string) (dto.RoutineResponse, error)
}

type RoutineService struct {
	repository  repositories.RoutineRepositoryInterface
	workoutRepo repositories.WorkoutRepositoryInterface
}

func NewRoutineService(repository repositories.RoutineRepositoryInterface, workoutRepo repositories.WorkoutRepositoryInterface) *RoutineService {
	return &RoutineService{
		repository:  repository,
		workoutRepo: workoutRepo,
	}
}

// Crear rutina y asignarla al usuario
func (service *RoutineService) CreateRoutine(userID primitive.ObjectID, routine dto.RoutineRequest) (dto.RoutineResponse, error) {
	modelRoutine := utils.ConvertRoutineRequestToModel(routine, userID)
	modelRoutine.IDUsuario = userID // <-- asignamos dueño

	result, err := service.repository.InsertarRutina(modelRoutine)
	if err != nil {
		return dto.RoutineResponse{}, err
	}

	oid, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return dto.RoutineResponse{}, errors.New("error al obtener ID de la rutina insertada")
	}
	modelRoutine.ID = oid

	return utils.ConvertRoutineModelToResponse(modelRoutine), nil
}

// Actualizar rutina solo si pertenece al usuario
func (service *RoutineService) UpdateRoutine(userID primitive.ObjectID, id string, routine dto.RoutineRequest) (dto.RoutineResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return dto.RoutineResponse{}, errors.New("ID inválido")
	}

	// Traer rutina existente
	existing, err := service.repository.ObtenerRutinaPorID(id)
	if err != nil {
		return dto.RoutineResponse{}, errors.New("rutina no encontrada")
	}

	// Verificar dueño
	if existing.IDUsuario != userID {
		return dto.RoutineResponse{}, errors.New("no tienes permiso para modificar esta rutina")
	}

	// Actualizar
	modelRoutine := utils.ConvertRoutineRequestToModel(routine, userID)
	modelRoutine.ID = objectID
	modelRoutine.IDUsuario = userID

	result, err := service.repository.ModificarRutina(modelRoutine)
	if err != nil {
		return dto.RoutineResponse{}, err
	}

	if result.MatchedCount == 0 {
		return dto.RoutineResponse{}, errors.New("rutina no encontrada")
	}

	return utils.ConvertRoutineModelToResponse(modelRoutine), nil
}

// Eliminar rutina solo si pertenece al usuario
func (service *RoutineService) DeleteRoutine(userID primitive.ObjectID, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID inválido")
	}

	// Traer rutina existente
	existing, err := service.repository.ObtenerRutinaPorID(id)
	if err != nil {
		return errors.New("rutina no encontrada")
	}

	if existing.IDUsuario != userID {
		return errors.New("no tienes permiso para eliminar esta rutina")
	}

	result, err := service.repository.EliminarRutina(objectID)
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("rutina no encontrada")
	}

	return nil
}

// Marcar rutina como realizada solo si pertenece al usuario
func (service *RoutineService) MarkRoutineAsDone(userID primitive.ObjectID, routineID string) (dto.RoutineResponse, error) {
	routineModel, err := service.repository.ObtenerRutinaPorID(routineID)
	if err != nil {
		return dto.RoutineResponse{}, errors.New("rutina no encontrada")
	}

	if routineModel.IDUsuario != userID {
		return dto.RoutineResponse{}, errors.New("no tienes permiso para marcar esta rutina como realizada")
	}

	routineInWorkout := models.RoutineInWorkout{
		Rutina:           routineModel,
		FechaRealizacion: time.Now(),
	}

	err = service.workoutRepo.AgregarRutinaAlWorkout(userID, routineInWorkout)
	if err != nil {
		return dto.RoutineResponse{}, fmt.Errorf("no se pudo agregar la rutina al workout: %v", err)
	}

	return utils.ConvertRoutineModelToResponse(routineModel), nil
}

// Obtener rutinas creadas por un usuario
func (service *RoutineService) GetRoutinesByUser(userID primitive.ObjectID) ([]dto.RoutineResponse, error) {
	routines, err := service.repository.ObtenerRutinasPorUsuario(userID)
	if err != nil {
		return nil, errors.New("no se pudieron obtener las rutinas del usuario")
	}

	if len(routines) == 0 {
		return nil, errors.New("el usuario no tiene rutinas creadas aún")
	}

	var response []dto.RoutineResponse
	for _, r := range routines {
		response = append(response, utils.ConvertRoutineModelToResponse(r))
	}

	return response, nil
}

// Obtener rutina por id
func (service *RoutineService) GetRoutineByID(userID primitive.ObjectID, routineID string) (dto.RoutineResponse, error) {
	routineModel, err := service.repository.ObtenerRutinaPorID(routineID)
	if err != nil {
		return dto.RoutineResponse{}, errors.New("rutina no encontrada")
	}

	if routineModel.IDUsuario != userID {
		return dto.RoutineResponse{}, errors.New("no tienes permiso para ver esta rutina")
	}

	return utils.ConvertRoutineModelToResponse(routineModel), nil
}
