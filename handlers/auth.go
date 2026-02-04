package handlers

import (
	"fiber-auth-neon-cube/database"
	"fiber-auth-neon-cube/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store *session.Store
}

func NewAuthHandler(store *session.Store) *AuthHandler {
	return &AuthHandler{store: store}
}

func (h *AuthHandler) ShowAuth(c *fiber.Ctx) error {
	return c.Render("auth", fiber.Map{
		"LoginError":    c.Query("login_error"),
		"RegisterError": c.Query("register_error"),
		"ShowRegister":  c.Query("show") == "register",
		"Success":       c.Query("success"),
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	var user models.User
	result := database.DB.Where("email = ?", email).First(&user)

	if result.Error != nil {
		return c.Redirect("/auth?login_error=Invalid+email+or+password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return c.Redirect("/auth?login_error=Invalid+email+or+password")
	}

	sess, _ := h.store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("user_email", user.Email)
	sess.Save()

	return c.Redirect("/dashboard")
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")
	confirmPassword := c.FormValue("confirm_password")

	if password != confirmPassword {
		return c.Redirect("/auth?show=register&register_error=Passwords+do+not+match")
	}

	if len(password) < 6 {
		return c.Redirect("/auth?show=register&register_error=Password+must+be+at+least+6+characters")
	}

	var count int64
	database.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return c.Redirect("/auth?show=register&register_error=Email+already+registered")
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := models.User{
		Email:    email,
		Password: string(hashedPassword),
	}
	database.DB.Create(&user)

	sess, _ := h.store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("user_email", user.Email)
	sess.Save()

	return c.Redirect("/dashboard")
}

func (h *AuthHandler) Dashboard(c *fiber.Ctx) error {
	sess, _ := h.store.Get(c)
	userEmail := sess.Get("user_email")

	if userEmail == nil {
		return c.Redirect("/auth")
	}

	return c.Render("dashboard", fiber.Map{
		"Email": userEmail,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	sess, _ := h.store.Get(c)
	sess.Destroy()
	return c.Redirect("/auth")
}
