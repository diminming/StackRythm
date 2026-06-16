package main

import (
	"encoding/binary"
	"log/slog"
	"math"
	"time"

	"fun.happy-dolphin/StackRythm/common/metrics"
	"github.com/shirou/gopsutil/v4/disk"
)

// FilesystemPerfMonitor 采集文件系统使用情况（每个挂载点一条消息）。
//
// 缓冲区格式（传入 Relayer.Send 的 data）：
//
//	[mountpoint_len: 4 bytes big-endian uint32]
//	[mountpoint:     mountpoint_len bytes      ]
//	[fstype_len:     4 bytes big-endian uint32 ]
//	[fstype:         fstype_len bytes          ]
//	[timestamp:      8 bytes big-endian uint64 ]  Unix milliseconds
//	repeated 8 fields:
//	  [metric_id: 4 bytes big-endian uint32]
//	  [value:     8 bytes big-endian uint64]
type FilesystemPerfMonitor struct {
	relayer  *Relayer
	interval time.Duration
}

func (m *FilesystemPerfMonitor) Run() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for range ticker.C {
		partitions, err := disk.Partitions(false) // false: 只采集实体磁盘分区，跳过虚拟文件系统
		if err != nil {
			slog.Error("failed to get disk partitions", "error", err)
			continue
		}

		for _, part := range partitions {
			usage, err := disk.Usage(part.Mountpoint)
			if err != nil {
				slog.Error("failed to get filesystem usage", "mountpoint", part.Mountpoint, "error", err)
				continue
			}

			mpBytes := []byte(part.Mountpoint)
			mpLen := len(mpBytes)
			ftBytes := []byte(part.Fstype)
			ftLen := len(ftBytes)

			// 4+mp + 4+ft + 8 timestamp + 8 * 12 metrics
			buffSize := 4 + mpLen + 4 + ftLen + 8 + 8*12
			buff := make([]byte, buffSize)

			pos := 0
			binary.BigEndian.PutUint32(buff[pos:pos+4], uint32(mpLen))
			pos += 4
			copy(buff[pos:pos+mpLen], mpBytes)
			pos += mpLen

			binary.BigEndian.PutUint32(buff[pos:pos+4], uint32(ftLen))
			pos += 4
			copy(buff[pos:pos+ftLen], ftBytes)
			pos += ftLen

			binary.BigEndian.PutUint64(buff[pos:pos+8], uint64(time.Now().UnixMilli()))
			pos += 8

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_TOTAL)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.Total)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_FREE)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.Free)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_USED)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.Used)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_USED_PERCENT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], math.Float64bits(usage.UsedPercent))
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_INODES_TOTAL)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.InodesTotal)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_INODES_USED)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.InodesUsed)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_INODES_FREE)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], usage.InodesFree)
			pos += 12

			binary.BigEndian.PutUint32(buff[pos:pos+4], metrics.LINUX_FS_INODES_USED_PERCENT)
			binary.BigEndian.PutUint64(buff[pos+4:pos+12], math.Float64bits(usage.InodesUsedPercent))

			m.relayer.Send(buff)
		}
	}
}
