package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

const (
	// Путь к директории с файлами интерфейсов
	filesDir = "/app/files"
	// Порт по умолчанию
	defaultPort = "8080"
)

// FileInfo представляет информацию о файле
type FileInfo struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Platform string `json:"platform"`
	Size     int64  `json:"size"`
}

// ListResponse представляет ответ со списком файлов
type ListResponse struct {
	Files []FileInfo `json:"files"`
}

func main() {
	// Проверяем наличие директории для файлов
	if _, err := os.Stat(filesDir); os.IsNotExist(err) {
		if err := os.MkdirAll(filesDir, 0755); err != nil {
			log.Fatalf("Не удалось создать директорию для файлов: %v", err)
		}
		// Создаем поддиректории для платформ
		platforms := []string{"android", "ios", "web"}
		for _, platform := range platforms {
			platformDir := filepath.Join(filesDir, platform)
			if err := os.MkdirAll(platformDir, 0755); err != nil {
				log.Fatalf("Не удалось создать директорию для платформы %s: %v", platform, err)
			}
		}
	}

	// Получаем порт из переменной окружения
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Создаем роутер
	r := mux.NewRouter()

	// API маршруты
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/files", listFiles).Methods("GET")
	api.HandleFunc("/files/{platform}", listFilesByPlatform).Methods("GET")
	api.HandleFunc("/files/{platform}/{filename:.*}", getFile).Methods("GET")

	// Health check
	r.HandleFunc("/health", healthCheck).Methods("GET")

	// Настраиваем CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(r)

	log.Printf("Сервер запущен на порту %s", port)
	log.Printf("Файлы хранятся в директории: %s", filesDir)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// healthCheck проверяет работоспособность сервиса
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// listFiles возвращает список всех файлов
func listFiles(w http.ResponseWriter, r *http.Request) {
	files, err := getAllFiles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ListResponse{Files: files})
}

// listFilesByPlatform возвращает список файлов для конкретной платформы
func listFilesByPlatform(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	platform := vars["platform"]

	// Проверяем валидность платформы
	if platform != "android" && platform != "ios" && platform != "web" {
		http.Error(w, "Неподдерживаемая платформа. Доступны: android, ios, web", http.StatusBadRequest)
		return
	}

	files, err := getFilesByPlatform(platform)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ListResponse{Files: files})
}

// getFile возвращает файл по платформе и имени файла
func getFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	platform := vars["platform"]
	filename := vars["filename"]

	// Проверяем валидность платформы
	if platform != "android" && platform != "ios" && platform != "web" {
		http.Error(w, "Неподдерживаемая платформа. Доступны: android, ios, web", http.StatusBadRequest)
		return
	}

	// Безопасный путь к файлу
	filePath := filepath.Join(filesDir, platform, filename)
	
	// Проверяем, что файл находится в разрешенной директории
	if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(filesDir)) {
		http.Error(w, "Недопустимый путь к файлу", http.StatusBadRequest)
		return
	}

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "Файл не найден", http.StatusNotFound)
		return
	}

	// Отдаем файл
	w.Header().Set("Content-Disposition", "attachment; filename="+filepath.Base(filename))
	http.ServeFile(w, r, filePath)
}

// getAllFiles возвращает список всех файлов из всех платформ
func getAllFiles() ([]FileInfo, error) {
	var files []FileInfo
	platforms := []string{"android", "ios", "web"}

	for _, platform := range platforms {
		platformFiles, err := getFilesByPlatform(platform)
		if err != nil {
			return nil, err
		}
		files = append(files, platformFiles...)
	}

	return files, nil
}

// getFilesByPlatform возвращает список файлов для конкретной платформы
func getFilesByPlatform(platform string) ([]FileInfo, error) {
	var files []FileInfo
	platformDir := filepath.Join(filesDir, platform)

	// Проверяем существование директории
	if _, err := os.Stat(platformDir); os.IsNotExist(err) {
		return files, nil
	}

	err := filepath.Walk(platformDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Пропускаем директории
		if info.IsDir() {
			return nil
		}

		// Получаем относительный путь от директории платформы
		relPath, err := filepath.Rel(platformDir, path)
		if err != nil {
			return err
		}

		files = append(files, FileInfo{
			Name:     info.Name(),
			Path:     relPath,
			Platform: platform,
			Size:     info.Size(),
		})

		return nil
	})

	return files, err
}
