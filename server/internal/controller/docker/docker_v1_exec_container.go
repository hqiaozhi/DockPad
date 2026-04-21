package docker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	v1 "DockPad/api/docker/v1"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gorilla/websocket"
	"github.com/moby/moby/client"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type TermSession struct {
	ID          string
	ContainerID string
	Pty         *client.HijackedResponse
	CreatedAt   time.Time
}

var (
	terminals     = make(map[string]*TermSession)
	terminalsLock sync.RWMutex
)

func (c *ControllerV1) ExecContainer(ctx context.Context, req *v1.ExecContainerReq) (res *v1.ExecContainerRes, err error) {
	gReq := ghttp.RequestFromCtx(ctx)
	if gReq == nil {
		return nil, fmt.Errorf("request context is nil")
	}

	if req.Id == "" {
		gReq.Response.WriteHeader(http.StatusBadRequest)
		return nil, fmt.Errorf("containerId is required")
	}

	hr, err := c.dockerLogic.ExecContainerInteractive(ctx, req.Id, []string{"/bin/sh"}, 24, 80)
	if err != nil {
		gReq.Response.WriteHeader(http.StatusInternalServerError)
		return nil, err
	}

	conn, err := upgrader.Upgrade(gReq.Response.Writer, gReq.Request, nil)
	if err != nil {
		hr.Close()
		gReq.Response.WriteHeader(http.StatusBadRequest)
		return nil, err
	}

	go copyFromContainer(conn, hr)
	copyToContainer(conn, hr)

	return nil, nil
}

func (c *ControllerV1) CreateTerminal(ctx context.Context, req *v1.CreateTerminalReq) (res *v1.CreateTerminalRes, err error) {
	sessionId := fmt.Sprintf("term-%d-%s", time.Now().UnixNano(), req.ContainerId)

	hr, err := c.dockerLogic.ExecContainerInteractive(ctx, req.ContainerId, []string{"/bin/sh"}, 24, 80)
	if err != nil {
		return nil, err
	}

	term := &TermSession{
		ID:          sessionId,
		ContainerID: req.ContainerId,
		Pty:         hr,
		CreatedAt:   time.Now(),
	}

	terminalsLock.Lock()
	terminals[sessionId] = term
	terminalsLock.Unlock()

	return &v1.CreateTerminalRes{
		SessionId: sessionId,
	}, nil
}

func (c *ControllerV1) Terminal(ctx context.Context, req *v1.TerminalReq) (res *v1.TerminalRes, err error) {
	gReq := ghttp.RequestFromCtx(ctx)
	if gReq == nil {
		return nil, fmt.Errorf("request context is nil")
	}

	sessionId := req.SessionId
	if sessionId == "" {
		gReq.Response.WriteHeader(http.StatusBadRequest)
		return nil, fmt.Errorf("sessionId is required")
	}

	terminalsLock.Lock()
	term, exists := terminals[sessionId]
	if !exists {
		terminalsLock.Unlock()
		gReq.Response.WriteHeader(http.StatusNotFound)
		return nil, fmt.Errorf("session not found or expired")
	}
	delete(terminals, sessionId)
	terminalsLock.Unlock()

	hr := term.Pty

	conn, err := upgrader.Upgrade(gReq.Response.Writer, gReq.Request, nil)
	if err != nil {
		hr.Close()
		gReq.Response.WriteHeader(http.StatusBadRequest)
		return nil, err
	}

	go copyFromContainer(conn, hr)
	copyToContainer(conn, hr)

	return nil, nil
}

func copyFromContainer(conn *websocket.Conn, hr *client.HijackedResponse) {
	buf := make([]byte, 4096)
	for {
		n, err := hr.Reader.Read(buf)
		if n > 0 {
			_ = conn.WriteMessage(websocket.BinaryMessage, buf[:n])
		}
		if err != nil {
			return
		}
	}
}

func copyToContainer(conn *websocket.Conn, hr *client.HijackedResponse) {
	for {
		msgType, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType == websocket.BinaryMessage {
			_, _ = hr.Conn.Write(message)
		}
	}
}

type WsTerminalReq struct {
	Command string `json:"command"`
	Rows    uint16 `json:"rows"`
	Cols    uint16 `json:"cols"`
}
