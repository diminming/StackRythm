package main

import (
	"encoding/binary"
	"log/slog"
	"math"
	"time"

	"fun.happy-dolphin/StackRythm/common/metrics"
	"github.com/shirou/gopsutil/v4/load"
)

type LoadPerfMonitor struct {
	relayer  *Relayer
	interval time.Duration
}

func (m *LoadPerfMonitor) Run() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for range ticker.C {
		avg, err := load.Avg()
		if err != nil {
			slog.Error("failed to get load average", "error", err)
			continue
		}

		// 8 bytes timestamp + 3 * (4 + 8) bytes for Load1/Load5/Load15
		buff := make([]byte, 8+3*12)

		binary.BigEndian.PutUint64(buff[0:8], uint64(time.Now().UnixMilli()))

		binary.BigEndian.PutUint32(buff[8:12], metrics.LINUX_LOAD_1MIN)
		binary.BigEndian.PutUint64(buff[12:20], math.Float64bits(avg.Load1))

		binary.BigEndian.PutUint32(buff[20:24], metrics.LINUX_LOAD_5MIN)
		binary.BigEndian.PutUint64(buff[24:32], math.Float64bits(avg.Load5))

		binary.BigEndian.PutUint32(buff[32:36], metrics.LINUX_LOAD_15MIN)
		binary.BigEndian.PutUint64(buff[36:44], math.Float64bits(avg.Load15))

		m.relayer.Send(buff)
	}
}
