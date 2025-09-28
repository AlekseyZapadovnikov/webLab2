package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"httpServer/conf"
	"httpServer/internal/service"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type CheckResponse struct {
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	R           float64 `json:"r"`
	Hit         bool    `json:"hit"`
	CurrentTime string  `json:"currentTime"`
	ExecTime    string  `json:"execTime"`
}

// Структура для передачи данных в шаблон
type PageData struct {
    History     []CheckResponse
    HistoryJSON template.JS
}


type httpServer struct {
	router  chi.Router
	server  *http.Server
	service *service.DotChecker
	tmpl    *template.Template  // шаблон html страницы
	history []CheckResponse     // Хранилище истории проверок
	mu      sync.RWMutex        // Мьютекс для безопасного доступа к истории
}

func NewHTTPServer(config conf.Config, service *service.DotChecker) *httpServer {
	// Парсим шаблон ОДИН РАЗ при создании сервера.
	// Если шаблон не найден или содержит ошибки, приложение не запустится.
	tmpl, err := template.ParseFiles("internal/server/templates/index.gohtml")
	if err != nil {
		panic("ОШИБКА: не удалось загрузить шаблон: " + err.Error())
	}

	s := &httpServer{
		router:  chi.NewRouter(),
		service: service,
		tmpl:    tmpl,                           // Сохраняем готовый шаблон
		history: make([]CheckResponse, 0),       // Инициализируем пустую историю
	}

	s.setupRoutes()

	s.server = &http.Server{
		Addr:    config.GetHost() + ":" + config.GetServerPort(),
		Handler: s.router,
	}

	return s
}

// setupRoutes регистрирует все маршруты приложения.
func (s *httpServer) setupRoutes() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://*", "https://*", "null"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Маршрут для главной страницы, которая генерируется сервером
	s.router.Get("/", s.handleIndexPage())

	// Маршрут для AJAX-запросов (проверка точки)
	s.router.Get("/check", s.handleCheck())

	// Маршрут для раздачи статических файлов (JS, CSS)
	workDir, _ := os.Getwd()
	staticDir := http.Dir(filepath.Join(workDir, "internal", "server", "static"))
	FileServer(s.router, "/static", staticDir)
}

func (s *httpServer) handleIndexPage() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        s.mu.RLock()
        // Конвертируем историю в JSON
        historyJSON, err := json.Marshal(s.history)
        if err != nil {
            // Обработка ошибки, если не удалось создать JSON
            s.mu.RUnlock()
            http.Error(w, "Could not serialize history", http.StatusInternalServerError)
            return
        }
        s.mu.RUnlock()

        data := PageData{
            History:     s.history,
            HistoryJSON: template.JS(historyJSON),
        }

        err = s.tmpl.Execute(w, data)
        if err != nil {
            http.Error(w, "Could not execute template", http.StatusInternalServerError)
            slog.Error("template execute error", slog.String("error", err.Error()))
        }
    }
}

func (s *httpServer) handleCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		xs := r.URL.Query().Get("x")
		ys := r.URL.Query().Get("y")
		rs := r.URL.Query().Get("r")
		if len(xs) >= 16 || len(ys) >= 16 || len(rs) > 5 {
			http.Error(w, "Input value is too long", http.StatusBadRequest)
			return 
		}

		x, err := strconv.ParseFloat(xs, 64)
		if err != nil {
			http.Error(w, "Invalid x value", http.StatusBadRequest)
			return
		}

		y, err := strconv.ParseFloat(ys, 64)
		if err != nil {
			http.Error(w, "Invalid y value", http.StatusBadRequest)
			return
		}

		rad, err := strconv.ParseFloat(rs, 64)
		if err != nil {
			http.Error(w, "Invalid r value", http.StatusBadRequest)
			return
		}
		
		slog.Info("Received check request", slog.Float64("x", x), slog.Float64("y", y), slog.Float64("r", rad))
		isHit := s.service.IsDotInArea(service.NewDot(x, y), rad)
		duration := time.Since(start)

		// Создаем один объект ответа, а не срез
		newRecord := CheckResponse{
			X:           x,
			Y:           y,
			R:           rad,
			Hit:         isHit,
			CurrentTime: time.Now().Format("2006-01-02 15:04:05"),
			ExecTime:    fmt.Sprintf("%.3fms", float64(duration.Microseconds())/1000.0),
		}

		// Безопасно добавляем новую запись в историю
		s.mu.Lock()
		s.history = append(s.history, newRecord)
		s.mu.Unlock()

		// Отправляем JSON-ответ клиенту (JS его всё ещё ждёт для обновления точки на графике)
		// Оборачиваем в срез, так как твой JS ожидает массив
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode([]CheckResponse{newRecord}); err != nil {
			slog.Error("Failed to encode response", slog.String("error", err.Error()))
		}
	}
}

// Start запускает HTTP-сервер.
func (s *httpServer) Start() error {
	slog.Info("Starting HTTP server", slog.String("address", s.server.Addr))
	return s.server.ListenAndServe()
}

// FileServer настраивает роутер для раздачи статических файлов.
func FileServer(r chi.Router, path string, root http.FileSystem) {
	fs := http.StripPrefix(path, http.FileServer(root))

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		fs.ServeHTTP(w, r)
	})
}