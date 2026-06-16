package main

import (
	"encoding/binary"
	"log/slog"
	"math"
	"time"

	"fun.happy-dolphin/StackRythm/common/metrics"
	"github.com/shirou/gopsutil/v4/cpu"
)

var ()

func init() {

}

type CPUPerfMonitor struct {
	relayer  *Relayer
	interval time.Duration
	period   time.Duration
}

func calculateCpuUsage(period time.Duration) ([]float64, error) {
	perf0, err := cpu.Times(false)
	if err != nil {
		slog.Error("failed to get CPU performance", "error", err)
		return nil, err
	}
	time.Sleep(period)
	perf1, err := cpu.Times(false)
	if err != nil {
		slog.Error("failed to get CPU performance", "error", err)
		return nil, err
	}
	delta := []float64{
		perf1[0].User - perf0[0].User,
		perf1[0].System - perf0[0].System,
		perf1[0].Idle - perf0[0].Idle,
		perf1[0].Nice - perf0[0].Nice,
		perf1[0].Iowait - perf0[0].Iowait,
		perf1[0].Irq - perf0[0].Irq,
		perf1[0].Softirq - perf0[0].Softirq,
		perf1[0].Steal - perf0[0].Steal,
		perf1[0].Guest - perf0[0].Guest,
		perf1[0].GuestNice - perf0[0].GuestNice,
	}
	total := 0.0
	for _, v := range delta {
		total += v
	}
	for i := range delta {
		delta[i] = delta[i] / total * 100
	}

	return delta, nil
}

func (m *CPUPerfMonitor) Run() {

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop() // 释放资源，防止内存泄漏

	// 启动一个无限循环来接收 Ticker 的信号
	for range ticker.C {
		usages, err := calculateCpuUsage(m.interval)
		if err != nil {
			slog.Error("failed to calculate CPU usage", "error", err)
			continue
		}

		buff := make([]byte, 8*len(usages)+4*len(usages)+8)
		binary.BigEndian.PutUint64(buff[0:8], uint64(time.Now().UnixMilli()))
		binary.BigEndian.PutUint32(buff[8:12], metrics.LINUX_CPU_USER)
		binary.BigEndian.PutUint64(buff[12:20], math.Float64bits(usages[0]))

		binary.BigEndian.PutUint32(buff[20:24], metrics.LINUX_CPU_SYSTEM)
		binary.BigEndian.PutUint64(buff[24:32], math.Float64bits(usages[1]))

		binary.BigEndian.PutUint32(buff[32:36], metrics.LINUX_CPU_IDLE)
		binary.BigEndian.PutUint64(buff[36:44], math.Float64bits(usages[2]))

		binary.BigEndian.PutUint32(buff[44:48], metrics.LINUX_CPU_NICE)
		binary.BigEndian.PutUint64(buff[48:56], math.Float64bits(usages[3]))

		binary.BigEndian.PutUint32(buff[56:60], metrics.LINUX_CPU_IOWAIT)
		binary.BigEndian.PutUint64(buff[60:68], math.Float64bits(usages[4]))

		binary.BigEndian.PutUint32(buff[68:72], metrics.LINUX_CPU_IRQ)
		binary.BigEndian.PutUint64(buff[72:80], math.Float64bits(usages[5]))

		binary.BigEndian.PutUint32(buff[80:84], metrics.LINUX_CPU_SOFTIRQ)
		binary.BigEndian.PutUint64(buff[84:92], math.Float64bits(usages[6]))

		binary.BigEndian.PutUint32(buff[92:96], metrics.LINUX_CPU_STEAL)
		binary.BigEndian.PutUint64(buff[96:104], math.Float64bits(usages[7]))

		binary.BigEndian.PutUint32(buff[104:108], metrics.LINUX_CPU_GUEST)
		binary.BigEndian.PutUint64(buff[108:116], math.Float64bits(usages[8]))

		binary.BigEndian.PutUint32(buff[116:120], metrics.LINUX_CPU_GUEST_NICE)
		binary.BigEndian.PutUint64(buff[120:128], math.Float64bits(usages[9]))

		m.relayer.Send(buff)
	}
}
