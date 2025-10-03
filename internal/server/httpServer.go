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
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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
	tmpl    *template.Template // шаблон html страницы
	history []CheckResponse    // хранилще истории проверок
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
		tmpl:    tmpl,                     // Сохраняем готовый шаблон
		history: make([]CheckResponse, 0), // Инициализируем пустую историю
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

	// Маршрут для главной страницы, которая генерируется сервером
	s.router.Get("/", s.handleIndexPage())

	// Маршрут для AJAX-запросов (проверка точки)
	s.router.Get("/check", s.handleCheck())

	// Упрощенный маршрут для раздачи статических файлов
	workDir, _ := os.Getwd()
	staticDir := http.Dir(filepath.Join(workDir, "internal", "server", "static"))

	// Создаем обработчик для статических файлов
	fileServer := http.StripPrefix("/static", http.FileServer(staticDir))

	// Говорим chi использовать этот обработчик для всех запросов, начинающихся с /static/
	s.router.Handle("/static/*", fileServer)
}

func (s *httpServer) handleIndexPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Конвертируем историю в JSON
		historyJSON, err := json.Marshal(s.history)
		if err != nil {
			// Обработка ошибки, если не удалось создать JSON
			http.Error(w, "Could not serialize history", http.StatusInternalServerError)
			return
		}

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

		isHit := s.service.IsDotInArea(service.NewDot(x, y), rad)
		duration := time.Since(start)
		slog.Info("Received check request", slog.Float64("x", x), slog.Float64("y", y), slog.Float64("r", rad), slog.Bool("hit", isHit))

		// Создаем один объект ответа, а не срез
		newRecord := CheckResponse{
			X:           x,
			Y:           y,
			R:           rad,
			Hit:         isHit,
			CurrentTime: time.Now().Format("2006-01-02 15:04:05"),
			ExecTime:    fmt.Sprintf("%.3fms", float64(duration.Microseconds())/1000.0),
		}

		s.history = append(s.history, newRecord)

		// Отправляем JSON-ответ клиенту
		w.Header().Set("Content-Type", "application/json")
		if dt, err := json.Marshal(newRecord); err != nil {
			slog.Error("Failed to encode response", slog.String("error", err.Error()))
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		} else {
			// slog.Info("json response", slog.String("data", string(dt)))
			fmt.Println(string(dt))
			w.Write(dt)
			w.WriteHeader(http.StatusOK)
		}
	}
}

// Start запускает HTTP-сервер.
func (s *httpServer) Start() error {
	slog.Info("Starting HTTP server", slog.String("address", s.server.Addr))
	return s.server.ListenAndServe()
}
