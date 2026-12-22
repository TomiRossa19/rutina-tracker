package main

import (
	"REC_CODERS/backend/database"
	"REC_CODERS/backend/handlers"
	"REC_CODERS/backend/repositories"
	"REC_CODERS/backend/routes"
	"REC_CODERS/backend/services"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inicialización de Gin
	router := gin.Default()

	// 2. Configuración de templates y archivos estáticos
	router.LoadHTMLGlob("backend/templates/*.html")
	router.Static("/static", "./backend/static")

	db := database.NewMongoDB()

	// Repositorios
	exerciseRepository := repositories.NewExerciseRepository(db)
	routineRepository := repositories.NewRoutineRepository(db)
	userRepository := repositories.NewUserRepository(db)
	workoutRepository := repositories.NewWorkoutRepository(db)
	sessionRepository := repositories.NewSessionRepository(db)
	logRepository := repositories.NewLogRepository(db)

	// Servicios
	exerciseService := services.NewExerciseService(exerciseRepository)
	routineService := services.NewRoutineService(routineRepository, workoutRepository)
	userService := services.NewUserService(userRepository)
	workoutService := services.NewWorkoutService(workoutRepository)
	statsService := services.NewStatsService(userRepository, workoutRepository, exerciseRepository)
	personalStatsService := services.NewPersonalStatsService(workoutRepository, exerciseRepository)

	// Handlers
	exerciseHandler := handlers.NewExerciseHandler(exerciseService)
	routineHandler := handlers.NewRoutineHandler(routineService)
	userHandler := handlers.NewUserHandler(userService)
	workoutHandler := handlers.NewWorkoutHandler(workoutService)
	authHandler := handlers.NewAuthHandler(sessionRepository, userRepository, workoutRepository)
	statsHandler := handlers.NewStatsHandler(statsService)
	personalStatsHandler := handlers.NewPersonalStatsHandler(personalStatsService)
	logHandler := handlers.NewLogHandler(logRepository)

	var logBuffer bytes.Buffer
	gin.DefaultWriter = io.MultiWriter(os.Stdout, &logBuffer)

	router.Use(func(c *gin.Context) {
		c.Next()

		// Excluir los GET
		if c.Request.Method == "GET" {
			return
		}

		// Obtener datos del usuario (si está autenticado)
		userID, _ := c.Get("user_id")
		userEmail, _ := c.Get("user_email")

		// Construir el mensaje del log
		msg := fmt.Sprintf(
			"%s | %d | %s | %s | user_id: %v | user_email: %v",
			time.Now().Format(time.RFC3339),
			c.Writer.Status(),
			c.ClientIP(),
			c.Request.Method+" "+c.Request.RequestURI,
			userID,
			userEmail,
		)

		// Guardar log en MongoDB
		_ = logRepository.SaveLog(msg)
	})

	//Configuración de todas las rutas en una sola llamada
	routes.SetupRoutes(
		router,
		authHandler,
		userHandler,
		exerciseHandler,
		routineHandler,
		workoutHandler,
		statsHandler,
		personalStatsHandler,
		logHandler,
	)

	log.Println("Iniciando el servidor en http://localhost:8080 ...")
	router.Run(":8080")
}
