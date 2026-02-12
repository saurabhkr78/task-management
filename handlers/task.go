package handlers

import (
	"task-management/database"
	"task-management/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func CreateTask(c *fiber.Ctx) error {
	task := new(models.Task)
	if err := c.BodyParser(task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Error on create task request", "data": err})
	}

	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	task.UserID = uint(claims["user_id"].(float64)) // JWT numbers are float64

	if err := database.DB.Create(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Couldn't create task", "data": err})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "Task created", "data": task})
}

func GetTasks(c *fiber.Ctx) error {
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	var tasks []models.Task
	if err := database.DB.Where(&models.Task{UserID: userID}).Find(&tasks).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Couldn't get tasks", "data": err})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "Tasks found", "data": tasks})
}

func UpdateTask(c *fiber.Ctx) error {
	id := c.Params("id")
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	var task models.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "Task not found"})
	}

	if task.UserID != userID {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "error", "message": "Unauthorized"})
	}

	type UpdateTaskInput struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}

	var updateData UpdateTaskInput
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Review your input", "data": err})
	}

	task.Title = updateData.Title
	task.Description = updateData.Description
	task.Status = updateData.Status

	database.DB.Save(&task)
	return c.JSON(fiber.Map{"status": "success", "message": "Task updated", "data": task})
}

func DeleteTask(c *fiber.Ctx) error {
	id := c.Params("id")
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	var task models.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "Task not found"})
	}

	if task.UserID != userID {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "error", "message": "Unauthorized"})
	}

	database.DB.Delete(&task)
	return c.JSON(fiber.Map{"status": "success", "message": "Task deleted"})
}
