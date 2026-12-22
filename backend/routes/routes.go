package routes

import (
	"REC_CODERS/backend/handlers"
	"REC_CODERS/backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas de la aplicación.
// Recibe el router (r) y todas las instancias de los handlers creadas en main.go
func SetupRoutes(
	r *gin.Engine,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	exerciseHandler *handlers.ExerciseHandler,
	routineHandler *handlers.RoutineHandler,
	workoutHandler *handlers.WorkoutHandler,
	statsHandler *handlers.StatsHandler,
	personalStatsHandler *handlers.PersonalStatsHandler,
	logHandler *handlers.LogHandler,
) {
	// Creamos el middleware de autenticación aquí dentro, usando los repositorios del authHandler.
	authMiddleware := middleware.AuthMiddlewareWithSession(authHandler.GetSessionRepo(), authHandler.GetUserRepo())

	// --- RUTAS DE PÁGINAS (HTML) ---
	r.GET("/", handlers.IndexPage)
	r.GET("/register", handlers.RegisterPage)
	r.GET("/login", handlers.LoginPage)
	r.GET("/user", handlers.UserDashboardPage)
	r.GET("/profile", handlers.ProfilePage)
	r.GET("/user/progress", handlers.UserProgressPage)
	r.GET("/exercises/catalog", handlers.ExercisesCatalogPage)
	r.GET("/admin", handlers.AdminDashboardPage)
	r.GET("/admin/exercises", handlers.AdminExercisesPage)
	r.GET("/admin/users", handlers.AdminUsersPage)
	r.GET("/admin/logs", handlers.AdminLogsPage)

	// --- RUTAS DE API DE AUTENTICACIÓN ---
	authAPI := r.Group("/auth")
	{
		authAPI.POST("/register", authHandler.Register)             // usuario //probado
		authAPI.POST("/login", authHandler.Login)                   // usuario //probado
		authAPI.POST("/logout", authMiddleware, authHandler.Logout) // usuario //probado
	}

	// --- RUTAS DE API DE ADMINISTRADOR ---
	adminAPI := r.Group("/admin")
	adminAPI.Use(authMiddleware, middleware.CheckAdmin())
	{
		adminAPI.GET("/allLogs", logHandler.GetLogs)
		adminAPI.GET("/allUsers", userHandler.GetAllUsers)
		adminAPI.POST("/exercises", exerciseHandler.CreateExercise)       //probado
		adminAPI.PUT("/exercises/:id", exerciseHandler.UpdateExercise)    //probado
		adminAPI.DELETE("/exercises/:id", exerciseHandler.DeleteExercise) //probado
		adminAPI.GET("/exercises/:id", exerciseHandler.GetExerciseByID)   //probado
		// adminAPI.GET("/users", userHandler.GetAllUsers) PARA CUANDO SE AGREGUE HANDLER
	}

	// --- RUTAS DE API DE USUARIO (Protegidas) ---
	userAPI := r.Group("/user")
	userAPI.Use(authMiddleware, middleware.CheckUser())
	{
		userAPI.PUT("/users/me", userHandler.UpdateUser)                //probado
		userAPI.GET("/users/me", userHandler.GetUserByID)               //probado
		userAPI.PATCH("/users/me/password", userHandler.ChangePassword) //probado

		userAPI.POST("/routines", routineHandler.CreateRoutine)       //probado
		userAPI.PUT("/routines/:id", routineHandler.UpdateRoutine)    //probado
		userAPI.DELETE("/routines/:id", routineHandler.DeleteRoutine) //probado
		userAPI.GET("/routines/mine", routineHandler.GetUserRoutines) //probado
		userAPI.GET("/routines/:id", routineHandler.GetRoutineByID)

		userAPI.GET("/workouts/mine", workoutHandler.GetWorkoutsByUser)             //probado
		userAPI.POST("/workouts/:routineID/done", routineHandler.MarkRoutineAsDone) //probado

		userAPI.GET("/stats", personalStatsHandler.GetPersonalStats) //probado
	}

	// --- RUTAS DE API MIXTAS (Cualquier usuario autenticado) ---
	exercisesAPI := r.Group("/exercises")
	exercisesAPI.Use(authMiddleware)
	{
		exercisesAPI.GET("", exerciseHandler.SearchExercises) //probado
	}

	// --- RUTAS DE ESTADÍSTICAS (Solo ADMIN) ---
	statsAPI := r.Group("/stats")
	statsAPI.Use(authMiddleware, middleware.CheckAdmin()) // <--- Solo administradores
	{
		statsAPI.GET("/global", statsHandler.GetGlobalStats) // admin //probado
	}
}
