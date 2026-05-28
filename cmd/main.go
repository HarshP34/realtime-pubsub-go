package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/harsh-patel/slack/internal/db"
	"github.com/harsh-patel/slack/internal/handler"
	"github.com/harsh-patel/slack/internal/repository"
	"github.com/harsh-patel/slack/internal/services"
)

 

  func main() {
	  if err := godotenv.Load(); err != nil {
		  log.Println("no .env file found, using system environment")
	  }
	  PORT := os.Getenv("PORT")
	  if PORT == "" {
		  PORT = "7001"
	  }
      // 1. Database
      database := db.Connect(os.Getenv("DATABASE_URL"))
      db.Migrate(database)

      // 2. Repositories
      userRepo := repository.NewPostgresUserRepository(database)
      roomRepo := repository.NewPostgresRoomRepository(database)

      // 3. Services
      userService := services.NewUserService(userRepo)
      roomService := services.NewRoomService(roomRepo, userRepo)

      // 4. Socket.io server
      connected := handler.NewConnectedUsers()
      rooms := handler.NewRoomMembers()
      pubsub := handler.NewRedisPubSub(os.Getenv("REDIS_URL"))
      io := handler.NewSocketServer(connected, rooms, userService, roomService, pubsub)
      go io.Serve()
      defer io.Close()

      // 5. Handlers
      userHandler := handler.NewUserHandler(userService)
      roomHandler := handler.NewRoomHandler(roomService)

      // 5. Router
      mux := http.NewServeMux()

      // User routes
      mux.HandleFunc("POST /users", userHandler.CreateUser)
      mux.HandleFunc("GET /users/{id}", userHandler.GetUser)
      mux.HandleFunc("GET /users", userHandler.GetAllUsers)

      // Room routes
      mux.HandleFunc("POST /rooms", roomHandler.CreateRoom)
      mux.HandleFunc("POST /rooms/dm", roomHandler.CreateDM)
      mux.HandleFunc("GET /rooms/{id}", roomHandler.GetRoom)
      mux.HandleFunc("POST /rooms/{id}/members", roomHandler.AddMember)
      mux.HandleFunc("DELETE /rooms/{id}/members/{userID}", roomHandler.RemoveMember)

      // Socket.io route
      mux.Handle("/socket.io/", io)

      // Static test page
      mux.Handle("/", http.FileServer(http.Dir("static")))

      log.Printf("server running on :%s", PORT)
      log.Fatal(http.ListenAndServe(":" + PORT, mux))
  }