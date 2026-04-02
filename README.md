# Stability Team - Task Manager API

Simple Task Manager REST API menggunakan Go dan Fiber framework.

## Setup

Install dependencies:

```bash
go mod tidy
```

Jalankan server:

```bash
go run main.go
```

Server berjalan di: `http://localhost:3000`

## Available Endpoints

| Method | Endpoint       | Deskripsi               |
| ------ | -------------- | ----------------------- |
| GET    | /tasks         | Ambil semua task        |
| GET    | /tasks/:id     | Ambil task berdasarkan ID |
| POST   | /tasks         | Buat task baru          |
| DELETE | /tasks/:id     | Hapus task berdasarkan ID |

## Contoh Request

**Buat task baru:**

```bash
curl -X POST http://localhost:3000/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Belajar Go", "done": false}'
```

**Ambil semua task:**

```bash
curl http://localhost:3000/tasks
```

---

## Issues yang Ditemukan

### Bug 1: GetTaskByID mengembalikan pointer ke loop variable

**File:** `store/task_store.go`

Kode asli menggunakan `for _, t := range Tasks` lalu return `&t`. Masalahnya, variabel `t` itu cuma salinan sementara dari elemen slice. Jadi pointer `&t` tidak menunjuk ke data asli di slice, tapi ke variabel temporary yang nilainya bisa berubah.

```go
// SEBELUM (bug)
for _, t := range Tasks {
    if t.ID == id {
        return &t  // pointer ke variabel loop, bukan ke slice
    }
}

// SESUDAH (fix)
for i := range Tasks {
    if Tasks[i].ID == id {
        return &Tasks[i]  // pointer ke elemen asli di slice
    }
}
```

### Bug 2: GetTask mengembalikan status 200 padahal task tidak ditemukan

**File:** `handlers/task_handler.go`

Ketika task tidak ada, harusnya response status `404 Not Found`, bukan `200 OK`.

```go
// SEBELUM (bug)
return c.Status(200).JSON(fiber.Map{"error": "task not found"})

// SESUDAH (fix)
return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "task tidak ditemukan"})
```

### Bug 3: CreateTask mengembalikan status 200 bukan 201

**File:** `handlers/task_handler.go`

Saat membuat resource baru, standar REST API menggunakan status `201 Created`.

```go
// SEBELUM (bug)
return c.JSON(task)

// SESUDAH (fix)
return c.Status(fiber.StatusCreated).JSON(newTask)
```

### Bug 4: Error dari strconv.Atoi diabaikan

**File:** `handlers/task_handler.go`

Kode asli menggunakan `id, _ := strconv.Atoi(idParam)` yang mengabaikan error. Kalau user kirim ID bukan angka (misalnya `/tasks/abc`), `id` jadi 0 dan tidak ada error message.

```go
// SEBELUM (bug)
id, _ := strconv.Atoi(idParam)

// SESUDAH (fix)
id, err := strconv.Atoi(idParam)
if err != nil {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "id harus berupa angka",
    })
}
```

### Bug 5: DeleteTask di store tidak return setelah hapus

**File:** `store/task_store.go`

Setelah menghapus elemen dari slice, loop tetap lanjut. Ini bisa menyebabkan index out of range atau skip elemen.

```go
// SEBELUM (bug)
func DeleteTask(id int) {
    for i, t := range Tasks {
        if t.ID == id {
            Tasks = append(Tasks[:i], Tasks[i+1:]...)
            // tidak ada return, loop lanjut!
        }
    }
}

// SESUDAH (fix)
func DeleteTaskByID(id int) bool {
    for i, t := range Tasks {
        if t.ID == id {
            Tasks = append(Tasks[:i], Tasks[i+1:]...)
            return true  // langsung return
        }
    }
    return false
}
```

### Bug 6: DeleteTask handler selalu bilang "deleted"

**File:** `handlers/task_handler.go`

Meskipun task dengan ID tersebut tidak ada, response tetap `{"message": "deleted"}`. Seharusnya cek dulu apakah task benar-benar ada.

```go
// SEBELUM (bug)
store.DeleteTask(id)
return c.JSON(fiber.Map{"message": "deleted"})

// SESUDAH (fix)
deleted := store.DeleteTaskByID(id)
if !deleted {
    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "task tidak ditemukan",
    })
}
return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "task berhasil dihapus"})
```

### Bug 7: CreateTask tidak auto-generate ID

**File:** `store/task_store.go`

ID task seharusnya di-generate otomatis oleh server, bukan dari input user. Kalau user kirim `{"id": 1}`, bisa terjadi duplikasi ID.

```go
// SESUDAH (fix) - AddTask sekarang auto-generate ID
func AddTask(task models.Task) models.Task {
    task.ID = nextID
    nextID++
    Tasks = append(Tasks, task)
    return task
}
```

---

## Improvement yang Ditambahkan

### Input Validation pada CreateTask

Ditambahkan validasi di endpoint `POST /tasks`:

1. **Title tidak boleh kosong** — Jika title kosong atau hanya spasi, API mengembalikan error 400 Bad Request
2. **Body request harus valid JSON** — Jika format JSON salah, API mengembalikan error yang jelas
3. **Whitespace di-trim** — Spasi berlebih di awal/akhir title dihapus otomatis

```go
task.Title = strings.TrimSpace(task.Title)
if task.Title == "" {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "title tidak boleh kosong",
    })
}
```

**Contoh response saat validasi gagal:**

```json
{
  "error": "title tidak boleh kosong"
}
```

---

## Struktur Project

```
stability/
├── main.go                  # Entry point, setup routes
├── handlers/
│   └── task_handler.go      # Logic untuk handle setiap endpoint
├── models/
│   └── task.go              # Definisi struct Task
├── store/
│   └── task_store.go        # Penyimpanan data (in-memory)
├── go.mod
├── go.sum
└── README.md
```