package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"hash/crc32"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

var (
	mgrAddr     = "localhost"
	mgrPort     = 2416
	watcherID   = ""
	channelSize = 100
)

type Relayer struct {
	MgrAddr   string
	MgrPort   int
	WatcherID string
	sendQueue chan []byte
	conn      net.Conn
}

func (r *Relayer) Send(data []byte) {
	select {
	case r.sendQueue <- data:
	default:
		slog.Warn("send queue is full, dropping data")
	}
}

func (r *Relayer) Connect(ctx context.Context) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(r.MgrAddr, strconv.Itoa(r.MgrPort)))
	if err != nil {
		return err
	}
	r.conn = conn
	return nil
}

func (r *Relayer) Launch(ctx context.Context) error {
	err := r.Connect(ctx)
	if err != nil {
		slog.Error("failed to connect to manager", "error", err)
		return err
	}

	defer r.conn.Close()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data, ok := <-r.sendQueue:
			if !ok {
				return errors.New("send queue is closed")
			}
			watcherIdLength := len(r.WatcherID)
			dataLength := len(data)
			slog.Info("length of data", "dataLength", dataLength)
			payloadLength := 26 + watcherIdLength + dataLength
			payload := make([]byte, payloadLength)
			payload[0] = 'S'
			payload[1] = 'R'
			binary.BigEndian.PutUint32(payload[2:6], uint32(watcherIdLength))
			copy(payload[6:6+watcherIdLength], []byte(r.WatcherID))
			ts := time.Now().UnixMilli()
			// slog.Info("current timestamp in milliseconds", "timestamp", ts)
			binary.BigEndian.PutUint64(payload[6+watcherIdLength:14+watcherIdLength], uint64(ts))
			binary.BigEndian.PutUint64(payload[14+watcherIdLength:22+watcherIdLength], uint64(dataLength))
			copy(payload[22+watcherIdLength:], data)

			table := crc32.MakeTable(crc32.IEEE)
			crc := crc32.Checksum(payload[:payloadLength-4], table)

			slog.Info("calculated crc32 checksum", "checksum", crc)

			binary.BigEndian.PutUint32(payload[22+watcherIdLength+len(data):], crc)

			n, err := r.conn.Write(payload)
			if err != nil {
				slog.Error("failed to send payload to manager", "error", err)
				return err
			}
			if n != len(payload) {
				slog.Error("short write: wrote %d of %d bytes", "written", n, "expected", len(payload))
				return errors.New("short write")
			}
			slog.Debug("sent payload to manager", "bytes", n)
		}
	}
}

func CreateRelayer() (*Relayer, error) {
	if watcherID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			slog.Error("failed to get hostname", "error", err)
			return nil, err
		}
		watcherID = hostname
	}

	if len(watcherID) > 64 {
		slog.Error("watcher_id is too long, it will be truncated to 64 characters")
		return nil, errors.New("watcher_id is too long")
	}

	return &Relayer{
		MgrAddr:   mgrAddr,
		MgrPort:   mgrPort,
		WatcherID: watcherID,
		sendQueue: make(chan []byte, channelSize),
	}, nil
}

func main() {
	var waitgroup sync.WaitGroup
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	flag.StringVar(&mgrAddr, "mgr_addr", "localhost", "manager address")
	flag.IntVar(&mgrPort, "mgr_port", 2416, "manager port")
	flag.StringVar(&watcherID, "watcher_id", "", "identity of this watcher, will be used as prefix of all metrics sent to manager")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	slog.Info("Watcher is running...")
	relayer, err := CreateRelayer()
	if err != nil {
		slog.Error("failed to create relayer", "error", err)
		return
	}

	waitgroup.Go(func() {
		cpuPerfMonitor := &CPUPerfMonitor{
			relayer:  relayer,
			interval: time.Second * 3,
			period:   time.Second * 1,
		}
		cpuPerfMonitor.Run()
	})
	waitgroup.Go(func() {
		memPerfMonitor := &MemoryPerfMonitor{
			relayer:  relayer,
			interval: time.Second * 3,
		}
		memPerfMonitor.Run()
	})
	waitgroup.Go(func() {
		loadPerfMonitor := &LoadPerfMonitor{
			relayer:  relayer,
			interval: time.Second * 3,
		}
		loadPerfMonitor.Run()
	})
	waitgroup.Go(func() {
		diskPerfMonitor := &DiskPerfMonitor{
			relayer:  relayer,
			interval: time.Second * 3,
		}
		diskPerfMonitor.Run()
	})
	waitgroup.Go(func() {
		fsPerfMonitor := &FilesystemPerfMonitor{
			relayer:  relayer,
			interval: time.Second * 10,
		}
		fsPerfMonitor.Run()
	})

	waitgroup.Go(func() {
		if err := relayer.Launch(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("relayer stopped with error", "error", err)
		}
	})
	waitgroup.Go(func() {
		<-c
		slog.Warn("got exit signal, shutting down...")
		cancel()
	})

	waitgroup.Wait()
}
