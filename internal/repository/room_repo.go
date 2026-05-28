package repository

import (
	"errors"

	"github.com/harsh-patel/slack/internal/domain"
)

  type RoomRepository interface {
      Save(room *domain.Room) error
      FindByID(id string) (*domain.Room, error)
      AddMember(roomID, userID string) error
      RemoveMember(roomID, userID string) error
  }

  type InMemoryRoomRepository struct {
      rooms map[string]*domain.Room
  }

  func NewInMemoryRoomRepository() *InMemoryRoomRepository {
      return &InMemoryRoomRepository{rooms: make(map[string]*domain.Room)}
  }

  func (r *InMemoryRoomRepository) Save(room *domain.Room) error {
      if _, exists := r.rooms[room.ID]; exists {
          return errors.New("room already exists")
      }
      r.rooms[room.ID] = room
      return nil
  }

  func (r *InMemoryRoomRepository) FindByID(id string) (*domain.Room, error) {
      room, exists := r.rooms[id]
      if !exists {
          return nil, nil
      }
      return room, nil
  }

  func (r *InMemoryRoomRepository) AddMember(roomID, userID string) error {
      room, exists := r.rooms[roomID]
      if !exists {
          return errors.New("room not found")
      }
      for _, id := range room.Members {
          if id == userID {
              return nil
          }
      }
      room.Members = append(room.Members, userID)
      return nil
  }

  func (r *InMemoryRoomRepository) RemoveMember(roomID, userID string) error {
      room, exists := r.rooms[roomID]
      if !exists {
          return errors.New("room not found")
      }
      for i, id := range room.Members {
          if id == userID {
              room.Members = append(room.Members[:i], room.Members[i+1:]...)
              return nil
          }
      }
      return errors.New("user not in room")
  }