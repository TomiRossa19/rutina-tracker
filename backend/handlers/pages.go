package handlers

import "github.com/gin-gonic/gin"

func LoginPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "login",
	})
}

func RegisterPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "register",
	})
}

func IndexPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "index",
	})
}

func UserDashboardPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "user-dashboard",
	})
}

// ShowProfilePage muestra la página de perfil del usuario.
func ProfilePage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "profile",
	})
}

func UserProgressPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "user-progress",
	})
}

func ExercisesCatalogPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "exercises-catalog",
	})
}

func AdminDashboardPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "admin-dashboard",
	})
}

func AdminExercisesPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "admin-exercises",
	})
}

func AdminUsersPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "admin-users",
	})
}

func AdminLogsPage(c *gin.Context) {
	c.HTML(200, "layout", gin.H{
		"TemplateName": "admin-logs",
	})
}
