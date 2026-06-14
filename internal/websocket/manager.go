package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// Message WebSocket 消息结构
type Message struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// ConfirmResult 设备确认结果
type ConfirmResult struct {
	MsgID string `json:"msgId"`
	Code  int    `json:"code"`  // 0=成功, 非0=失败
	Error string `json:"error"` // 失败原因
}

// Connection 连接封装
type Connection struct {
	ID       uint64
	DeviceID string
	Conn     *websocket.Conn
	mu       sync.Mutex
}

func (c *Connection) Send(msg interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Conn.WriteJSON(msg)
}

func (c *Connection) Close() {
	c.Conn.Close()
}

// DeviceInfo 设备信息（对外展示）
type DeviceInfo struct {
	DeviceID    string `json:"deviceId"`
	ConnID      uint64 `json:"connId"`
	ConnectedAt string `json:"connectedAt"`
}

// Manager WebSocket 连接管理器
type Manager struct {
	mu         sync.RWMutex
	devices    map[string]*Connection
	connTimes  map[string]time.Time
	counter    uint64
	confirmMap sync.Map
	handlers map[string]func(conn *Connection, msg *Message)
	upgrader websocket.Upgrader
}

func NewManager() *Manager {
	m := &Manager{
		devices:   make(map[string]*Connection),
		connTimes: make(map[string]time.Time),
		handlers:  make(map[string]func(conn *Connection, msg *Message)),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}

	m.handlers["ping"] = m.handlePing
	m.handlers["param_confirm"] = m.handleParamConfirm

	return m
}

func (m *Manager) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("deviceId")
	if deviceID == "" {
		http.Error(w, "missing deviceId", http.StatusBadRequest)
		return
	}

	ws, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}

	id := atomic.AddUint64(&m.counter, 1)
	conn := &Connection{
		ID:       id,
		DeviceID: deviceID,
		Conn:     ws,
	}

	m.mu.Lock()
	if old, exists := m.devices[deviceID]; exists {
		old.Close()
	}
	m.devices[deviceID] = conn
	m.connTimes[deviceID] = time.Now()
	m.mu.Unlock()

	log.Printf("[WS] device connected: %s (conn#%d)", deviceID, id)
	go m.readLoop(conn)
}

func (m *Manager) GetDevice(deviceID string) *Connection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.devices[deviceID]
}

func (m *Manager) ListDevices() []DeviceInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]DeviceInfo, 0, len(m.devices))
	for id, conn := range m.devices {
		connTime := m.connTimes[id]
		list = append(list, DeviceInfo{
			DeviceID:    id,
			ConnID:      conn.ID,
			ConnectedAt: connTime.Format("2006-01-02 15:04:05"),
		})
	}
	return list
}

func (m *Manager) WaitConfirm(msgID string, timeout time.Duration) (ConfirmResult, error) {
	ch := make(chan ConfirmResult, 1)
	m.confirmMap.Store(msgID, ch)
	defer m.confirmMap.Delete(msgID)
	defer close(ch)

	select {
	case result := <-ch:
		return result, nil
	case <-time.After(timeout):
		return ConfirmResult{}, fmt.Errorf("timeout waiting for device confirm")
	}
}

func (m *Manager) StoreConfirmChan(msgID string, ch chan ConfirmResult) {
	m.confirmMap.Store(msgID, ch)
}

func (m *Manager) DeleteConfirmChan(msgID string) {
	m.confirmMap.Delete(msgID)
}

func (m *Manager) readLoop(conn *Connection) {
	defer func() {
		m.removeDevice(conn)
		conn.Close()
	}()

	for {
		_, data, err := conn.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[WS] read error device=%s: %v", conn.DeviceID, err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Printf("[WS] unmarshal error device=%s: %v", conn.DeviceID, err)
			continue
		}

		handler, ok := m.handlers[msg.Type]
		if !ok {
			log.Printf("[WS] unknown message type=%s device=%s", msg.Type, conn.DeviceID)
			continue
		}
		handler(conn, &msg)
	}
}

func (m *Manager) handlePing(conn *Connection, msg *Message) {
	resp := Message{
		ID:   msg.ID,
		Type: "pong",
	}
	conn.Send(resp)
}

func (m *Manager) handleParamConfirm(conn *Connection, msg *Message) {
	var result ConfirmResult
	if err := json.Unmarshal(msg.Payload, &result); err != nil {
		log.Printf("[WS] parse confirm error device=%s: %v", conn.DeviceID, err)
		return
	}

	if ch, ok := m.confirmMap.Load(result.MsgID); ok {
		select {
		case ch.(chan ConfirmResult) <- result:
		default:
			log.Printf("[WS] confirm channel full msgId=%s", result.MsgID)
		}
	}

	log.Printf("[WS] param confirmed device=%s msgId=%s code=%d", conn.DeviceID, result.MsgID, result.Code)
}

func (m *Manager) removeDevice(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if current, exists := m.devices[conn.DeviceID]; exists && current.ID == conn.ID {
		delete(m.devices, conn.DeviceID)
		delete(m.connTimes, conn.DeviceID)
		log.Printf("[WS] device disconnected: %s (conn#%d)", conn.DeviceID, conn.ID)
	}
}
