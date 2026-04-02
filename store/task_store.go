package store

import "stability-test-task-api/models"

// Tasks menyimpan semua data task di memory
var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

// nextID untuk auto-increment ID task baru
var nextID = 3

// GetAllTasks mengembalikan semua task yang ada
func GetAllTasks() []models.Task {
	return Tasks
}

// GetTaskByID mencari task berdasarkan ID
// Mengembalikan pointer ke elemen asli di slice, bukan copy dari loop variable
func GetTaskByID(id int) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i] // FIX: pakai index, bukan &t dari range
		}
	}
	return nil
}

// AddTask menambah task baru dengan auto-increment ID
func AddTask(task models.Task) models.Task {
	task.ID = nextID
	nextID++
	Tasks = append(Tasks, task)
	return task
}

// DeleteTaskByID menghapus task berdasarkan ID
// Mengembalikan true kalau task ditemukan dan dihapus, false kalau tidak ada
func DeleteTaskByID(id int) bool {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true // FIX: langsung return setelah hapus
		}
	}
	return false
}
