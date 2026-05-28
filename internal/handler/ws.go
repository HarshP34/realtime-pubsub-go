package handler

import (
	"errors"
	"log"
	"net/http"
	"sync"

	socketio "github.com/googollee/go-socket.io"
	"github.com/googollee/go-socket.io/engineio"
	"github.com/googollee/go-socket.io/engineio/transport"
	"github.com/googollee/go-socket.io/engineio/transport/polling"
	"github.com/googollee/go-socket.io/engineio/transport/websocket"

	"github.com/harsh-patel/slack/internal/services"
)

var allowOrigin = func(r *http.Request) bool { return true }

type ConnectedUsers struct {
	mu    sync.RWMutex
	users map[string]string // socketID → userID
}

func NewConnectedUsers() *ConnectedUsers {
	return &ConnectedUsers{users: make(map[string]string)}
}

func (c *ConnectedUsers) Add(socketID, userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.users[socketID] = userID
}

func (c *ConnectedUsers) Remove(socketID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.users, socketID)
}

func (c *ConnectedUsers) All() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]string)
	for k, v := range c.users {
		result[k] = v
	}
	return result
}

type RoomMembers struct {
	mu      sync.RWMutex
	members map[string]map[string]struct{} // roomID → set of userIDs
}

func NewRoomMembers() *RoomMembers {
	return &RoomMembers{members: make(map[string]map[string]struct{})}
}

func (r *RoomMembers) Join(roomID, userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.members[roomID] == nil {
		r.members[roomID] = make(map[string]struct{})
	}
	r.members[roomID][userID] = struct{}{}
}

func (r *RoomMembers) Leave(roomID, userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.members[roomID], userID)
}

func (r *RoomMembers) LeaveAll(userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, members := range r.members {
		delete(members, userID)
	}
}

func (r *RoomMembers) Get(roomID string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]string, 0, len(r.members[roomID]))
	for userID := range r.members[roomID] {
		list = append(list, userID)
	}
	return list
}

func (r *RoomMembers) Has(roomID, userID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.members[roomID][userID]
	return ok
}

func NewSocketServer(connected *ConnectedUsers, rooms *RoomMembers, userSvc *services.UserService, roomSvc *services.RoomService, pubsub *RedisPubSub) *socketio.Server {
	io := socketio.NewServer(&engineio.Options{
		Transports: []transport.Transport{
			&polling.Transport{CheckOrigin: allowOrigin},
			&websocket.Transport{CheckOrigin: allowOrigin},
		},
	})

	pubsub.Subscribe(func(roomID string, msg map[string]interface{}) {
		go io.BroadcastToRoom("/", roomID, "message", msg)
	})

	io.OnConnect("/", func(s socketio.Conn) error {
		u := s.URL()
		log.Printf("OnConnect URL: %s", u.String())
		userID := u.Query().Get("userID")
		if userID == "" {
			log.Println("connect rejected: missing userID")
			return errors.New("userID required")
		}
		user, err := userSvc.GetUserByID(userID)
		if err != nil {
			log.Printf("connect rejected: db error for userID=%s: %v", userID, err)
			return errors.New("unknown userID")
		}
		if user == nil {
			log.Printf("connect rejected: userID=%s not found in db", userID)
			return errors.New("unknown userID")
		}
		s.SetContext(userID)
		connected.Add(s.ID(), userID)
		log.Printf("connected: socketID=%s userID=%s", s.ID(), userID)
		return nil
	})

	io.OnEvent("/", "join", func(s socketio.Conn, roomID string) {
		userID := s.Context().(string)
		room, err := roomSvc.GetRoom(roomID)
		if err != nil || room == nil {
			s.Emit("room_error", "room not found: "+roomID)
			return
		}
		isMember := false
		for _, id := range room.Members {
			if id == userID {
				isMember = true
				break
			}
		}
		if !isMember {
			s.Emit("room_error", "you are not a member of room: "+roomID)
			return
		}
		s.Join(roomID)
		rooms.Join(roomID, userID)
		log.Printf("%s joined room %s", s.ID(), roomID)
		io.BroadcastToRoom("/", roomID, "user_joined", userID)
	})

	io.OnEvent("/", "message", func(s socketio.Conn, msg map[string]interface{}) {
		roomID, _ := msg["roomID"].(string)
		if roomID == "" {
			return
		}
		userID := s.Context().(string)
		if !rooms.Has(roomID, userID) {
			log.Printf("message blocked: userID=%s has not joined room=%s", userID, roomID)
			s.Emit("room_error", "you have not joined room: "+roomID)
			return
		}
		msg["senderID"] = userID
		log.Printf("message from %s to room %s: %v", s.ID(), roomID, msg)
		if err := pubsub.Publish(msg); err != nil {
			log.Println("redis publish error:", err)
		}
	})

	io.OnEvent("/", "leave", func(s socketio.Conn, roomID string) {
		userID := s.Context().(string)
		s.Leave(roomID)
		rooms.Leave(roomID, userID)
		io.BroadcastToRoom("/", roomID, "user_left", userID)
	})

	io.OnEvent("/", "get_members", func(s socketio.Conn, roomID string) {
		s.Emit("room_members", map[string]interface{}{
			"roomID":  roomID,
			"members": rooms.Get(roomID),
		})
	})

	io.OnDisconnect("/", func(s socketio.Conn, reason string) {
		userID, _ := s.Context().(string)
		connected.Remove(s.ID())
		if userID != "" {
			rooms.LeaveAll(userID)
		}
		log.Println("disconnected:", s.ID(), reason)
	})

	io.OnError("/", func(s socketio.Conn, err error) {
		log.Println("error:", err)
	})

	return io
}