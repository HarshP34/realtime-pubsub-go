package hub

import "github.com/gorilla/websocket"
 
 type Client struct {
      hub    *Hub
      conn   *websocket.Conn
      send   chan []byte
      userID string   // which user owns this connection
      roomID string   // which room they joined
  }

//   Message — a routable message

  type Message struct {
      RoomID  string   // where to deliver
      Payload []byte   // the actual content
  }

  // Hub — the switchboard

  type Hub struct {
      rooms      map[string]map[*Client]bool  // roomID → set of clients
      broadcast  chan Message                 // message + destination room
      register   chan *Client
      unregister chan *Client
  }

  // Constructor

  func NewHub() *Hub {
      return &Hub{
          rooms:      make(map[string]map[*Client]bool),
          broadcast:  make(chan Message),
          register:   make(chan *Client),
          unregister: make(chan *Client),
      }
  }

  //  Run() Method

  func (h *Hub) Run() {
      for {
          select {

          case client := <-h.register:
              if _, ok := h.rooms[client.roomID]; !ok {
                  h.rooms[client.roomID] = make(map[*Client]bool)
              }
              h.rooms[client.roomID][client] = true

          case client := <-h.unregister:
              if room, ok := h.rooms[client.roomID]; ok {
                  if _, ok := room[client]; ok {
                      delete(room, client)
                      close(client.send)
                      // clean up empty room
                      if len(room) == 0 {
                          delete(h.rooms, client.roomID)
                      }
                  }
              }

          case msg := <-h.broadcast:
              if room, ok := h.rooms[msg.RoomID]; ok {
                  for client := range room {
                      select {
                      case client.send <- msg.Payload:
                      default:
                          close(client.send)
                          delete(room, client)
                      }
                  }
              }
          }
      }
  }

    // NewClient creates and registers a client into the hub
  func (h *Hub) NewClient(conn *websocket.Conn, userID, roomID string) *Client {
      return &Client{
          hub:    h,
          conn:   conn,
          send:   make(chan []byte, 256),
          userID: userID,
          roomID: roomID,
      }
  }

  func (h *Hub) Register(client *Client) {
      h.register <- client
  }


//   readPump — reads from WebSocket, sends to hub

  const maxMessageSize = 512

  func (c *Client) ReadPump() {
      defer func() {
          c.hub.unregister <- c
          c.conn.Close()
      }()

      c.conn.SetReadLimit(maxMessageSize)

      for {
          _, message, err := c.conn.ReadMessage()
          if err != nil {
              break  // client disconnected
          }
          c.hub.broadcast <- Message{
              RoomID:  c.roomID,
              Payload: message,
          }
      }
  }


//   writePump — reads from send channel, writes to WebSocket

  func (c *Client) WritePump() {
      defer c.conn.Close()

      for {
          message, ok := <-c.send
          if !ok {
              // hub closed the channel
              c.conn.WriteMessage(websocket.CloseMessage, []byte{})
              return
          }
          c.conn.WriteMessage(websocket.TextMessage, message)
      }
  }