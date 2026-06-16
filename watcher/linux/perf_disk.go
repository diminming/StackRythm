package main

import (
	"encoding/binary"
	"log/slog"
	"time"

	"fun.happy-dolphin/StackRythm/common/metrics"
	"github.com/shirou/gopsutil/v4/disk"
)

// DiskPerfMonitor 采集磁盘 I/O 性能数据（每块磁盘设备一条消息）。
//
// 缓冲区格式（传入 Relayer.Send 的 data）：
//
//	[device_name_len: 4 bytes big-endian uint32]
//	[device_name:     device_name_len bytes     ]
//	[timestamp:       8 bytes big-endian uint64  ]  Unix milliseconds
//	repeated 11 fields:
//	  [metric_id: 4 bytes big-endian uint32]
//	  [value:     8 bytes big-endian uint64]
type DiskPerfMonitor struct {
	relayer  *Relayer
	interval time.Duration
}

func (m *DiskPerfMonitor) Run() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for range ticker.C {
		counters, err := disk.IOCounters()
		if err != nil {
			slog.Error("failed to get disk I/O counters", "error", err)
			continue
		}

		for name, stat := range counters {
			nameBytes := []byte(name)
			nameLen := len(nameBytes)

			// 4 bytes name len + name + 8 bytes timestamp + 11 * 12 bytes metrics
			buffSize := 4 + nameLen + 8 + 11*12
			buff := make([]byte, buffSize)

			pos := 0
			binary.BigEndian.PutUint32(buff[pos:pos+4], uint32(nameLen))
			pos += 4
			copy(buff[pos:pos+nameLen], nameBytes)
			pos += nameLen
			binary.BigEndian.PutUint64(buff[pos:pos+8], uint64(time.Now().UnixMilli()))
			pos += 8

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_READ_COUNT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.ReadCount)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_MERGED_READ_COUNT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.MergedReadCount)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_WRITE_COUNT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.WriteCount)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_MERGED_WRITE_COUNT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.MergedWriteCount)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_READ_BYTES)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.ReadBytes)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_WRITE_BYTES)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.WriteBytes)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_READ_TIME)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.ReadTime)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_WRITE_TIME)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.WriteTime)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_IOPS_IN_PROGRESS)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.IopsInProgress)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_IO_TIME)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.IoTime)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_DISK_WEIGHTED_IO)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], stat.WeightedIO)

			m.relayer.Send(buff)
		}
	}
}
