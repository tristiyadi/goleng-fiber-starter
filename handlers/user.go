package handlers

import (
	"go-backend/database"
	"go-backend/models"
	"go-backend/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// GetAllUsers retrieves users with pagination, sorting, and filtering.
func GetAllUsers(c *fiber.Ctx) error {
	db := database.DB

	// Pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	// Filters
	search := c.Query("search", "")
	role := c.Query("role", "")
	status := c.Query("status", "active") // active, archived, all

	query := db.Model(&models.User{})

	// Archive status logic
	if status == "archived" {
		query = query.Unscoped().Where("deleted_at IS NOT NULL")
	} else if status == "all" {
		query = query.Unscoped()
	}

	if search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if role != "" {
		query = query.Where("role = ?", role)
	}

	// Sorting
	sortBy := c.Query("sort_by", "created_at")
	order := c.Query("order", "desc")
	query = query.Order(sortBy + " " + order)

	var users []models.User
	var total int64
	query.Count(&total)

	if err := query.Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not fetch users", "data": err.Error()})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data": fiber.Map{
			"users": users,
			"meta": fiber.Map{
				"total": total,
				"page":  page,
				"limit": limit,
			},
		},
	})
}

// GetUser retrieves a single user by ID.
func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	return c.JSON(fiber.Map{"status": "success", "data": user})
}

// CreateUser creates a new user.
func CreateUser(c *fiber.Ctx) error {
	type CreateInput struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	var input CreateInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid input", "data": err.Error()})
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not hash password", "data": nil})
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: hashedPassword,
		Role:     input.Role,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not create user", "data": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{"status": "success", "data": user})
}

// UpdateUser updates an existing user.
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	type UpdateInput struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}

	var input UpdateInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid input", "data": err.Error()})
	}

	user.Name = input.Name
	user.Email = input.Email
	user.Role = input.Role

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not update user", "data": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "data": user})
}

// ArchiveUser soft-deletes a user.
func ArchiveUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	if err := database.DB.Delete(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not archive user", "data": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "User archived successfully"})
}

// RestoreUser restores an archived user.
func RestoreUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := database.DB.Unscoped().Where("id = ?", id).First(&user).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	if err := database.DB.Unscoped().Model(&user).Update("deleted_at", nil).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not restore user", "data": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "User restored successfully", "data": user})
}

// PermanentDeleteUser permanently deletes a user.
func PermanentDeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	if err := database.DB.Unscoped().Delete(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Could not delete user permanently", "data": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "User permanently deleted"})
}
