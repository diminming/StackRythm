package main

import (
	"context"
	"testing"
	"time"
)

func Test_cpu_perf_monitor(t *testing.T) {
	relayer, err := CreateRelayer()
	if err != nil {
		t.Fatalf("failed to create relayer: %v", err)
	}
	go relayer.Launch(context.Background())

	monitor := &CPUPerfMonitor{
		relayer:  relayer,
		interval: time.Second * 3,
		period:   time.Second * 1,
	}
	monitor.Run()
	time.Sleep(time.Second * 10)
	context.Background().Done()
}
