package handlers

import (
	"strconv"
	"strings"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

// GetTasks mengembalikan semua task
func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.Status(fiber.StatusOK).JSON(tasks)
}

// GetTask mengembalikan satu task berdasarkan ID
func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// FIX: handle error dari Atoi, jangan diabaikan pakai _
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "id harus berupa angka",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		// FIX: status 200 -> 404 karena task tidak ditemukan
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task tidak ditemukan",
		})
	}

	return c.Status(fiber.StatusOK).JSON(task)
}

// CreateTask membuat task baru dengan validasi input
func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "format request body tidak valid",
		})
	}

	// IMPROVEMENT: validasi input - title tidak boleh kosong
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title tidak boleh kosong",
		})
	}

	// Buat task baru lewat store (ID otomatis di-generate)
	newTask := store.AddTask(task)

	// FIX: status 200 -> 201 karena resource baru dibuat
	return c.Status(fiber.StatusCreated).JSON(newTask)
}

// DeleteTask menghapus task berdasarkan ID
func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// FIX: handle error dari Atoi
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "id harus berupa angka",
		})
	}

	// FIX: cek apakah task benar-benar ada sebelum bilang "deleted"
	deleted := store.DeleteTaskByID(id)
	if !deleted {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task tidak ditemukan",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "task berhasil dihapus",
	})
}
