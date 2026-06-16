package main

import (
	"encoding/binary"
	"log/slog"
	"time"

	"fun.happy-dolphin/StackRythm/common/metrics"
	"github.com/shirou/gopsutil/v4/mem"
)

var ()

func init() {

}

type MemoryPerfMonitor struct {
	relayer  *Relayer
	interval time.Duration
}

func (m *MemoryPerfMonitor) Run() {

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop() // 释放资源，防止内存泄漏

	// 启动一个无限循环来接收 Ticker 的信号
	for range ticker.C {
		memStat, err := mem.VirtualMemory()
		if err != nil {
			slog.Error("failed to get memory performance", "error", err)
			continue
		}

		buff := make([]byte, 416) // 8 bytes for timestamp + (4 + 8) bytes * 34 fields for memory metrics

		// 将内存性能数据编码到 buff 中
		// 这里我们假设有一个预定义的协议来编码这些数据，具体实现可以根据需要调整
		binary.BigEndian.PutUint64(buff[0:8], uint64(time.Now().UnixMilli()))
		binary.BigEndian.PutUint32(buff[8:12], metrics.LINUX_MEMORY_TOTAL)
		binary.BigEndian.PutUint64(buff[12:20], memStat.Total)
		binary.BigEndian.PutUint32(buff[20:24], metrics.LINUX_MEMORY_AVAILABLE)
		binary.BigEndian.PutUint64(buff[24:32], memStat.Available)
		binary.BigEndian.PutUint32(buff[32:36], metrics.LINUX_MEMORY_USED)
		binary.BigEndian.PutUint64(buff[36:44], memStat.Used)
		binary.BigEndian.PutUint32(buff[44:48], metrics.LINUX_MEMORY_USEDPERCENT)
		binary.BigEndian.PutUint64(buff[48:56], uint64(memStat.UsedPercent*100))
		binary.BigEndian.PutUint32(buff[56:60], metrics.LINUX_MEMORY_FREE)
		binary.BigEndian.PutUint64(buff[60:68], memStat.Free)
		binary.BigEndian.PutUint32(buff[68:72], metrics.LINUX_MEMORY_BUFFERS)
		binary.BigEndian.PutUint64(buff[72:80], memStat.Buffers)
		binary.BigEndian.PutUint32(buff[80:84], metrics.LINUX_MEMORY_CACHED)
		binary.BigEndian.PutUint64(buff[84:92], memStat.Cached)
		binary.BigEndian.PutUint32(buff[92:96], metrics.LINUX_MEMORY_WRITEBACK)
		binary.BigEndian.PutUint64(buff[96:104], memStat.WriteBack)
		binary.BigEndian.PutUint32(buff[104:108], metrics.LINUX_MEMORY_DIRTY)
		binary.BigEndian.PutUint64(buff[108:116], memStat.Dirty)
		binary.BigEndian.PutUint32(buff[116:120], metrics.LINUX_MEMORY_WRITEBACKTMP)
		binary.BigEndian.PutUint64(buff[120:128], memStat.WriteBackTmp)
		binary.BigEndian.PutUint32(buff[128:132], metrics.LINUX_MEMORY_SHARED)
		binary.BigEndian.PutUint64(buff[132:140], memStat.Shared)
		binary.BigEndian.PutUint32(buff[140:144], metrics.LINUX_MEMORY_SLAB)
		binary.BigEndian.PutUint64(buff[144:152], memStat.Slab)
		binary.BigEndian.PutUint32(buff[152:156], metrics.LINUX_MEMORY_SRECLAIMABLE)
		binary.BigEndian.PutUint64(buff[156:164], memStat.Sreclaimable)
		binary.BigEndian.PutUint32(buff[164:168], metrics.LINUX_MEMORY_SUNRECLAIM)
		binary.BigEndian.PutUint64(buff[168:176], memStat.Sunreclaim)
		binary.BigEndian.PutUint32(buff[176:180], metrics.LINUX_MEMORY_PAGETABLES)
		binary.BigEndian.PutUint64(buff[180:188], memStat.PageTables)
		binary.BigEndian.PutUint32(buff[188:192], metrics.LINUX_MEMORY_SWAPCACHED)
		binary.BigEndian.PutUint64(buff[192:200], memStat.SwapCached)
		binary.BigEndian.PutUint32(buff[200:204], metrics.LINUX_MEMORY_COMMITLIMIT)
		binary.BigEndian.PutUint64(buff[204:212], memStat.CommitLimit)
		binary.BigEndian.PutUint32(buff[212:216], metrics.LINUX_MEMORY_COMMITTEDAS)
		binary.BigEndian.PutUint64(buff[216:224], memStat.CommittedAS)
		binary.BigEndian.PutUint32(buff[224:228], metrics.LINUX_MEMORY_HIGHTOTAL)
		binary.BigEndian.PutUint64(buff[228:236], memStat.HighTotal)
		binary.BigEndian.PutUint32(buff[236:240], metrics.LINUX_MEMORY_HIGHFREE)
		binary.BigEndian.PutUint64(buff[240:248], memStat.HighFree)
		binary.BigEndian.PutUint32(buff[248:252], metrics.LINUX_MEMORY_LOWTOTAL)
		binary.BigEndian.PutUint64(buff[252:260], memStat.LowTotal)
		binary.BigEndian.PutUint32(buff[260:264], metrics.LINUX_MEMORY_LOWFREE)
		binary.BigEndian.PutUint64(buff[264:272], memStat.LowFree)
		binary.BigEndian.PutUint32(buff[272:276], metrics.LINUX_MEMORY_SWAPTOTAL)
		binary.BigEndian.PutUint64(buff[276:284], memStat.SwapTotal)
		binary.BigEndian.PutUint32(buff[284:288], metrics.LINUX_MEMORY_SWAPFREE)
		binary.BigEndian.PutUint64(buff[288:296], memStat.SwapFree)
		binary.BigEndian.PutUint32(buff[296:300], metrics.LINUX_MEMORY_MAPPED)
		binary.BigEndian.PutUint64(buff[300:308], memStat.Mapped)
		binary.BigEndian.PutUint32(buff[308:312], metrics.LINUX_MEMORY_VMALLOCTOTAL)
		binary.BigEndian.PutUint64(buff[312:320], memStat.VmallocTotal)
		binary.BigEndian.PutUint32(buff[320:324], metrics.LINUX_MEMORY_VMALLOCUSED)
		binary.BigEndian.PutUint64(buff[324:332], memStat.VmallocUsed)
		binary.BigEndian.PutUint32(buff[332:336], metrics.LINUX_MEMORY_VMALLOCCHUNK)
		binary.BigEndian.PutUint64(buff[336:344], memStat.VmallocChunk)
		binary.BigEndian.PutUint32(buff[344:348], metrics.LINUX_MEMORY_HUGEPAGESTOTAL)
		binary.BigEndian.PutUint64(buff[348:356], memStat.HugePagesTotal)
		binary.BigEndian.PutUint32(buff[356:360], metrics.LINUX_MEMORY_HUGEPAGESFREE)
		binary.BigEndian.PutUint64(buff[360:368], memStat.HugePagesFree)
		binary.BigEndian.PutUint32(buff[368:372], metrics.LINUX_MEMORY_HUGEPAGESRSVD)
		binary.BigEndian.PutUint64(buff[372:380], memStat.HugePagesRsvd)
		binary.BigEndian.PutUint32(buff[380:384], metrics.LINUX_MEMORY_HUGEPAGESSURP)
		binary.BigEndian.PutUint64(buff[384:392], memStat.HugePagesSurp)
		binary.BigEndian.PutUint32(buff[392:396], metrics.LINUX_MEMORY_HUGEPAGESIZE)
		binary.BigEndian.PutUint64(buff[396:404], memStat.HugePageSize)
		binary.BigEndian.PutUint32(buff[404:408], metrics.LINUX_MEMORY_ANONHUGEPAGES)
		binary.BigEndian.PutUint64(buff[408:416], memStat.AnonHugePages)

		m.relayer.Send(buff)
	}
}
