package containers

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	v1 "DockPad/api/containers/v1"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type TerminalSession struct {
	SessionID   string
	ContainerID string
	Command     string
	Rows        int
	Cols        int
}

var (
	sessions  = make(map[string]*TerminalSession)
	sessionMu sync.RWMutex
)

func (c *ControllerV1) CreateTerminal(ctx context.Context, req *v1.CreateTerminalReq) (res *v1.CreateTerminalRes, err error) {
	sessionID := uuid.New().String()
	sessionMu.Lock()
	sessions[sessionID] = &TerminalSession{
		SessionID:   sessionID,
		ContainerID: req.ContainerId,
		Command:     "/bin/sh",
		Rows:        24,
		Cols:        80,
	}
	sessionMu.Unlock()

	return &v1.CreateTerminalRes{
		SessionId: sessionID,
	}, nil
}

func (c *ControllerV1) Terminal(ctx context.Context, req *v1.TerminalReq) (res *v1.TerminalRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, fmt.Errorf("cannot get HTTP request")
	}

	sessionMu.RLock()
	session, exists := sessions[req.SessionId]
	sessionMu.RUnlock()

	if !exists {
		r.Response.WriteStatus(http.StatusNotFound, "Session not found")
		return nil, nil
	}

	conn, err := upgrader.Upgrade(r.Response.Writer, r.Request, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	dockerSvc := c.logic.SVC.DockerService

	execResp, err := dockerSvc.ExecContainerInteractive(context.Background(), session.ContainerID, []string{session.Command}, session.Rows, session.Cols)
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("Failed to exec: %v", err)))
		return nil, err
	}
	defer execResp.Close()

	go func() {
		buf := make([]byte, 1024)
		for {
			_, reader, err := conn.NextReader()
			if err != nil {
				return
			}
			for {
				n, err := reader.Read(buf)
				if err != nil {
					break
				}
				_, _ = execResp.Conn.Write(buf[:n])
			}
		}
	}()

	buf := make([]byte, 1024)
	for {
		n, err := execResp.Conn.Read(buf)
		if err != nil {
			break
		}
		err = conn.WriteMessage(websocket.BinaryMessage, buf[:n])
		if err != nil {
			break
		}
	}

	sessionMu.Lock()
	delete(sessions, req.SessionId)
	sessionMu.Unlock()

	return nil, nil
}
