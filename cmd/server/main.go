package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	_ "github.com/exerayy/avito-room-booking/docs"
	"github.com/exerayy/avito-room-booking/internal/api"
	"github.com/exerayy/avito-room-booking/internal/config"
	"github.com/exerayy/avito-room-booking/internal/repository"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Room Booking API
// @version 1.0
// @description API для бронирования переговорных комнат
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {token}

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "server configuration file")
	flag.Parse()
	cfg := config.MustLoad(configPath)

	log := mustMakeLogger(cfg.LogLevel)

	if err := run(cfg, log); err != nil {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, log *slog.Logger) error {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBConfig.Host, cfg.DBConfig.Port, cfg.DBConfig.User, cfg.DBConfig.Password, cfg.DBConfig.DBName,
	)
	db, err := repository.New(log, connStr)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)
	slotRepo := repository.NewSlotRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	authService := service.NewAuthService(log, userRepo, cfg.JWTSecret)
	roomService := service.NewRoomService(log, roomRepo, scheduleRepo)
	slotService := service.NewSlotService(log, slotRepo, scheduleRepo)
	bookingService := service.NewBookingService(log, bookingRepo, slotRepo)

	infoHandler := api.NewInfoHandler(log)
	authHandlerFull := api.NewAuthHandlerFull(log, authService, cfg.JWTSecret)
	roomHandler := api.NewRoomHandler(log, roomService)
	slotHandler := api.NewSlotHandler(log, slotService, roomService)
	bookingHandler := api.NewBookingHandler(log, bookingService)

	middleware := api.NewMiddleware(log, cfg.JWTSecret)

	router := mux.NewRouter()

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	router.HandleFunc("/_info", infoHandler.InfoHandler).Methods("GET")

	router.HandleFunc("/register", authHandlerFull.Register).Methods("POST")
	router.HandleFunc("/login", authHandlerFull.Login).Methods("POST")
	router.HandleFunc("/dummyLogin", authHandlerFull.DummyLogin).Methods("POST")

	router.Handle("/rooms/list", middleware.AuthRequired(http.HandlerFunc(roomHandler.List))).Methods("GET")
	router.Handle("/rooms/create", middleware.AuthRequired(middleware.RequireRole("admin")(http.HandlerFunc(roomHandler.Create)))).Methods("POST")

	router.Handle("/rooms/{roomId}/schedule/create", middleware.AuthRequired(middleware.RequireRole("admin")(http.HandlerFunc(roomHandler.CreateSchedule)))).Methods("POST")

	router.Handle("/rooms/{roomId}/slots/list", middleware.AuthRequired(http.HandlerFunc(slotHandler.ListAvailable))).Methods("GET")

	router.Handle("/bookings/create", middleware.AuthRequired(middleware.RequireRole("user")(http.HandlerFunc(bookingHandler.Create)))).Methods("POST")
	router.Handle("/bookings/list", middleware.AuthRequired(middleware.RequireRole("admin")(http.HandlerFunc(bookingHandler.ListAll)))).Methods("GET")
	router.Handle("/bookings/my", middleware.AuthRequired(middleware.RequireRole("user")(http.HandlerFunc(bookingHandler.ListMy)))).Methods("GET")
	router.Handle("/bookings/{bookingId}/cancel", middleware.AuthRequired(middleware.RequireRole("user")(http.HandlerFunc(bookingHandler.Cancel)))).Methods("POST")

	server := http.Server{
		Addr:    cfg.Address,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		if err := server.Shutdown(context.Background()); err != nil {
			log.Error("erroneous shutdown", "error", err)
		}
	}()

	log.Info("Сервер запущен", "Address", cfg.Address)
	log.Info("Документация Swagger доступна на http://localhost" + cfg.Address + "/swagger/index.html")
	if err := http.ListenAndServe(cfg.Address, router); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	default:
		panic("unknown log level: " + logLevel)
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level, AddSource: true})
	return slog.New(handler)
}
