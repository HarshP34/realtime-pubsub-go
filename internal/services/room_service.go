package services

import (
	"errors"
	"sort"
	"strings"

	"github.com/harsh-patel/slack/internal/domain"
	"github.com/harsh-patel/slack/internal/repository"
)

  type RoomService struct {
      roomRepo repository.RoomRepository
      userRepo repository.UserRepository
  }

  func NewRoomService(roomRepo repository.RoomRepository, userRepo repository.UserRepository) *RoomService {
      return &RoomService{roomRepo: roomRepo, userRepo: userRepo}
  }

  func (s *RoomService) CreateRoom(id, name string) error {
      room := &domain.Room{
          ID:      id,
          Name:    name,
          Members: []string{},
      }
      return s.roomRepo.Save(room)
  }

  func (s *RoomService) CreateDM(userID1, userID2 string) error {
      ids := []string{userID1, userID2}
      sort.Strings(ids)
      roomID := "dm:" + strings.Join(ids, ":")

      room := &domain.Room{
          ID:      roomID,
          Name:    "DM",
          Members: ids,
      }
      return s.roomRepo.Save(room)
  }

  func (s *RoomService) AddMember(roomID, userID string) error {
      user, err := s.userRepo.FindByID(userID)
      if err != nil {
          return err
      }
      if user == nil {
          return errors.New("user not found")
      }
      return s.roomRepo.AddMember(roomID, userID)
  }

  func (s *RoomService) RemoveMember(roomID, userID string) error {
      return s.roomRepo.RemoveMember(roomID, userID)
  }

  func (s *RoomService) GetRoom(roomID string) (*domain.Room, error) {
           return s.roomRepo.FindByID(roomID)
  }