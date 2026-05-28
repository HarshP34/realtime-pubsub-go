package handler

import (
	"encoding/json"
	"net/http"

	"github.com/harsh-patel/slack/internal/services"
)

type RoomHandler struct {
	service *services.RoomService
}

func NewRoomHandler(service *services.RoomService) *RoomHandler {
	return &RoomHandler{service: service}
}

func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if err := h.service.CreateRoom(body.ID, body.Name); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (h *RoomHandler) CreateDM(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID1 string `json:"userID1"`
		UserID2 string `json:"userID2"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if err := h.service.CreateDM(body.UserID1, body.UserID2); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "dm created"})
}

func (h *RoomHandler) GetRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	room, err := h.service.GetRoom(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if room == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "room not found"})
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (h *RoomHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("id")
	var body struct {
		UserID string `json:"userID"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if err := h.service.AddMember(roomID, body.UserID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "member added"})
}

func (h *RoomHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("id")
	userID := r.PathValue("userID")
	if err := h.service.RemoveMember(roomID, userID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "member removed"})
}