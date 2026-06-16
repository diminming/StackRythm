package main

import (
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/panjf2000/gnet/v2"

	"fun.happy-dolphin/StackRythm/server/config"
	"fun.happy-dolphin/StackRythm/server/parser"
	"fun.happy-dolphin/StackRythm/server/restful"
	"fun.happy-dolphin/StackRythm/server/store"
)

type CoreServer struct {
	gnet.BuiltinEventEngine

	eng       gnet.Engine
	Addr      string
	Multicore bool
	batch     uint32
	coreQueue chan *Message
}

type Message struct {
	WatchID   *string
	Timestamp *int64
	Body      []byte
}

func (msg Message) GetWatchID() *string {
	return msg.WatchID
}

func (srv *CoreServer) OnBoot(eng gnet.Engine) gnet.Action {
	srv.eng = eng
	slog.Info("Server is listening...", "multicore", srv.Multicore, "addr", srv.Addr)
	go srv.handler()

	return gnet.None
}

func (srv *CoreServer) OnShutdown(eng gnet.Engine) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := store.Close(ctx); err != nil {
		slog.Error("failed to close metric store", "error", err)
	}
}

func (srv *CoreServer) handler() {
	for {
		msg, ok := <-srv.coreQueue
		if ok {
			metrics, err := parser.ParseMetrics(msg.GetWatchID(), msg.Body)
			if err != nil {
				slog.Error("failed to parse metrics", "error", err)
				continue
			}
			if err := store.SaveMetrics(context.Background(), metrics); err != nil {
				slog.Error("failed to persist metrics", "watchID", msg.GetWatchID(), "error", err)
				continue
			}
		}
	}
}

func (srv *CoreServer) OnTraffic(c gnet.Conn) gnet.Action {
	for range 10 {
		payload, err := c.Peek(6)
		if err != nil {
			if errors.Is(err, io.ErrShortBuffer) {
				break
			} else {
				slog.Error("can't read data from conn", "error", err)
				return gnet.Close
			}
		}

		if payload[0] != 'S' || payload[1] != 'R' {
			slog.Error("got a packet does not conform to the rules...")
			return gnet.Close
		}

		watchIdLength := int(binary.BigEndian.Uint32(payload[2:6]))

		pos := 6 + watchIdLength
		payload, err = c.Peek(pos)
		if err != nil {
			if errors.Is(err, io.ErrShortBuffer) {
				break
			} else {
				slog.Error("can't read valid data from conn", "error", err)
				return gnet.Close
			}
		}

		if len(payload) < pos {
			slog.Error("unexpected short data", "expected", pos, "actual", len(payload))
			return gnet.None
		}

		watchIdBuff := make([]byte, watchIdLength)
		copy(watchIdBuff, payload[6:pos])
		watchId := string(watchIdBuff)
		ptr_watchId := &watchId

		pos = pos + 16
		payload, err = c.Peek(pos)
		if err != nil {
			if errors.Is(err, io.ErrShortBuffer) {
				break
			} else {
				slog.Error("can't read valid data from conn", "error", err)
				return gnet.Close
			}
		}

		if len(payload) < pos {
			slog.Error("unexpected short data", "expected", pos, "actual", len(payload))
			return gnet.None
		}

		timestamp := int64(binary.BigEndian.Uint64(payload[pos-16 : pos-8]))
		slog.Info("extracted timestamp from data", "timestamp", timestamp)

		bodyLength := int(binary.BigEndian.Uint64(payload[pos-8 : pos]))
		slog.Info("length of data", "bodyLength", bodyLength)

		ptr_timestamp := &timestamp
		pos = pos + bodyLength + 4

		payload, err = c.Peek(pos)
		if err != nil {
			if errors.Is(err, io.ErrShortBuffer) {
				break
			} else {
				slog.Error("can't read valid data from conn", "error", err)
				return gnet.Close
			}
		}

		if len(payload) < pos {
			slog.Error("unexpected short data", "expected", pos, "actual", len(payload))
			return gnet.None
		}

		table := crc32.MakeTable(crc32.IEEE)
		crc := crc32.Checksum(payload[:pos-4], table)

		expectedCrc := binary.BigEndian.Uint32(payload[pos-4:])
		if crc != expectedCrc {
			slog.Error("crc check failed", "expected", expectedCrc, "actual", crc)
			return gnet.Close
		}

		bodyBuff := make([]byte, bodyLength)
		copy(bodyBuff, payload[pos-bodyLength-4:pos-4])

		srv.coreQueue <- &Message{
			WatchID:   ptr_watchId,
			Timestamp: ptr_timestamp,
			Body:      bodyBuff,
		}

		c.Discard(pos)

	}
	return gnet.None
}

func main() {

	slog.Info("Starting server...")

	configPath := os.Getenv("STACKRYTHM_CONFIG")
	if configPath == "" {
		configPath = "./config.json"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		return
	}

	err = store.InitMongoDBStore(cfg.Storage.MongoDB)
	if err != nil {
		slog.Error("failed to initialize mongodb metric store", "error", err)
		return
	}

	go func() {
		restfulServer := restful.NewRestfulServer()
		if err := restfulServer.Run(); err != nil {
			slog.Error("failed to start restful server", "error", err)
		}
	}()

	srv := &CoreServer{
		Addr:      cfg.Server.Addr,
		Multicore: cfg.Server.Multicore,
		batch:     cfg.Server.Batch,
		coreQueue: make(chan *Message, cfg.Server.QueueSize),
	}

	err = gnet.Run(srv, srv.Addr, gnet.WithMulticore(srv.Multicore))
	if err != nil {
		slog.Error("failed to start server", "error", err)
	}

}
