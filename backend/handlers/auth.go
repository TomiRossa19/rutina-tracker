package handlers

import (
	"REC_CODERS/backend/auth"
	"REC_CODERS/backend/models"
	"REC_CODERS/backend/repositories"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuthHandler struct {
	sessionRepo repositories.SessionRepositoryInterface
	userRepo    repositories.UserRepositoryInterface
	workoutRepo repositories.WorkoutRepositoryInterface
}

func NewAuthHandler(sessionRepo repositories.SessionRepositoryInterface, userRepo repositories.UserRepositoryInterface, workoutRepo repositories.WorkoutRepositoryInterface) *AuthHandler {
	return &AuthHandler{
		sessionRepo: sessionRepo,
		userRepo:    userRepo,
		workoutRepo: workoutRepo,
	}
}

// 📌 POST /register
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		NombreUsuario string `json:"nombre_usuario" binding:"required"`
		Email         string `json:"email" binding:"required,email"`
		Password      string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos los campos son requeridos y el email debe ser válido"})
		return
	}

	// Verificar duplicados
	if _, err := h.userRepo.ObtenerUsuarioPorEmail(req.Email); err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email ya registrado"})
		return
	}
	if _, err := h.userRepo.ObtenerUsuarioPorUsername(req.NombreUsuario); err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nombre de usuario ya registrado"})
		return
	}

	// Hashear contraseña
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo procesar la contraseña"})
		return
	}

	// Crear usuario con rol por defecto "User"
	user := models.User{
		ID:            primitive.NewObjectID(),
		NombreUsuario: req.NombreUsuario,
		Email:         req.Email,
		Password:      hashedPassword,
		Rol:           "User",
	}

	// Insertar usuario en DB
	if _, err := h.userRepo.InsertarUsuario(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar el usuario"})
		return
	}

	// Crear workout inicial vacío
	workout := models.Workout{
		IDUsuario:         user.ID,
		RutinasRealizadas: []models.RoutineInWorkout{},
	}

	if _, err := h.workoutRepo.CrearWorkout(workout); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Usuario creado, pero falló la creación del workout"})
		return
	}

	// Generar token JWT con rol incluido
	tokenString, err := auth.GenerateToken(user.ID, user.Email, user.Rol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el token"})
		return
	}

	// 🔹 Crear sesión automáticamente para que el token sea válido
	session := models.Session{
		ID:        primitive.NewObjectID(),
		UserID:    user.ID,
		Token:     tokenString,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if _, err := h.sessionRepo.CrearSesion(session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Usuario creado, pero falló la creación de la sesión"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Usuario, workout inicial y sesión creados exitosamente",
		"user_id": user.ID.Hex(),
		"token":   tokenString,
	})
}

// 📌 POST /login
func (h *AuthHandler) Login(c *gin.Context) {
	// CORRECCIÓN: Cambiamos ShouldBindJSON por PostForm
	var req struct {
		EmailOrUsername string `json:"email_or_username"`
		Password        string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Intentar buscar usuario por email
	user, err := h.userRepo.ObtenerUsuarioPorEmail(req.EmailOrUsername)
	if err != nil {
		// Si no se encuentra por email, intentar por username
		user, err = h.userRepo.ObtenerUsuarioPorUsername(req.EmailOrUsername)
		if err != nil {
			// No se encontró por ninguno
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
			return
		}
	}

	// ... (el resto de la función de Login se mantiene exactamente igual)
	// Validar contraseña
	if !auth.CheckPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
		return
	}

	// Generar token JWT con rol incluido
	tokenString, err := auth.GenerateToken(user.ID, user.Email, user.Rol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el token"})
		return
	}

	// ... (la parte de guardar sesión también se mantiene igual)
	session := models.Session{
		ID:        primitive.NewObjectID(),
		UserID:    user.ID,
		Token:     tokenString,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if _, err := h.sessionRepo.CrearSesion(session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo guardar la sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login exitoso",
		"token":   tokenString,
	})
}

// 📌 POST /logout
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, _ := c.Get("user_id")
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token requerido"})
		return
	}

	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	if _, err := h.sessionRepo.EliminarSesionPorToken(token); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo cerrar la sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout exitoso",
		"user_id": userID,
	})
}

// GetSessionRepo permite que otros paquetes accedan al sessionRepo.
func (h *AuthHandler) GetSessionRepo() repositories.SessionRepositoryInterface {
	return h.sessionRepo
}

// GetUserRepo permite que otros paquetes accedan al userRepo.
func (h *AuthHandler) GetUserRepo() repositories.UserRepositoryInterface {
	return h.userRepo
}
