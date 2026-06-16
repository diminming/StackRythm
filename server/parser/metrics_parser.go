package parser

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"

	"fun.happy-dolphin/StackRythm/common/metrics"
)

const (
	Float64Metric int = 1
	Uint64Metric  int = 2

	GroupFlat int = 1
	GroupDisk int = 2
	GroupFS   int = 3
)

type MetricMeta struct {
	ValueType int
	Group     int
}

var validMetrics = map[uint32]MetricMeta{
	metrics.LINUX_CPU_USER:                {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_SYSTEM:              {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_IDLE:                {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_NICE:                {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_IOWAIT:              {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_IRQ:                 {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_SOFTIRQ:             {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_STEAL:               {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_GUEST:               {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_CPU_GUEST_NICE:          {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_TOTAL:            {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_AVAILABLE:        {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_USED:             {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_USEDPERCENT:      {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_FREE:             {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_BUFFERS:          {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_CACHED:           {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_WRITEBACK:        {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_DIRTY:            {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_WRITEBACKTMP:     {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SHARED:           {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SLAB:             {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SRECLAIMABLE:     {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SUNRECLAIM:       {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_PAGETABLES:       {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SWAPCACHED:       {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_COMMITLIMIT:      {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_COMMITTEDAS:      {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HIGHTOTAL:        {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HIGHFREE:         {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_LOWTOTAL:         {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_LOWFREE:          {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SWAPTOTAL:        {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_SWAPFREE:         {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_MAPPED:           {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_VMALLOCTOTAL:     {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_VMALLOCUSED:      {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_VMALLOCCHUNK:     {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HUGEPAGESTOTAL:   {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HUGEPAGESFREE:    {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HUGEPAGESRSVD:    {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HUGEPAGESSURP:    {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_HUGEPAGESIZE:     {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_MEMORY_ANONHUGEPAGES:    {ValueType: Uint64Metric, Group: GroupFlat},
	metrics.LINUX_LOAD_1MIN:               {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_LOAD_5MIN:               {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_LOAD_15MIN:              {ValueType: Float64Metric, Group: GroupFlat},
	metrics.LINUX_DISK_READ_COUNT:         {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_MERGED_READ_COUNT:  {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_WRITE_COUNT:        {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_MERGED_WRITE_COUNT: {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_READ_BYTES:         {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_WRITE_BYTES:        {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_READ_TIME:          {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_WRITE_TIME:         {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_IOPS_IN_PROGRESS:   {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_IO_TIME:            {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_DISK_WEIGHTED_IO:        {ValueType: Uint64Metric, Group: GroupDisk},
	metrics.LINUX_FS_TOTAL:                {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_FREE:                 {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_USED:                 {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_USED_PERCENT:         {ValueType: Float64Metric, Group: GroupFS},
	metrics.LINUX_FS_INODES_TOTAL:         {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_INODES_USED:          {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_INODES_FREE:          {ValueType: Uint64Metric, Group: GroupFS},
	metrics.LINUX_FS_INODES_USED_PERCENT:  {ValueType: Float64Metric, Group: GroupFS},
}

type Metric struct {
	WatcherID *string `bson:"watcher_id" json:"watcher_id"`
	Timestamp int64   `bson:"timestamp" json:"timestamp"`
	Type      uint32  `bson:"type" json:"type"`
	Value     any     `bson:"value" json:"value"`
	Device    *string `bson:"device,omitempty" json:"device,omitempty"`
	MountPath *string `bson:"mount_path,omitempty" json:"mount_path,omitempty"`
	FSType    *string `bson:"fs_type,omitempty" json:"fs_type,omitempty"`
}

func ParseMetrics(watcherId *string, body []byte) ([]Metric, error) {
	if metrics, err := parseFlatMetrics(watcherId, body); err == nil {
		return metrics, nil
	}

	if metrics, err := parseDiskMetrics(watcherId, body); err == nil {
		return metrics, nil
	}

	if metrics, err := parseFilesystemMetrics(watcherId, body); err == nil {
		return metrics, nil
	}

	return nil, fmt.Errorf("unsupported payload format")
}

func parseFlatMetrics(watcherId *string, body []byte) ([]Metric, error) {
	if len(body) < 8 {
		return nil, fmt.Errorf("invalid body size: %d", len(body))
	}
	if (len(body)-8)%12 != 0 {
		return nil, fmt.Errorf("invalid flat payload size: %d", len(body))
	}

	values := make([]Metric, 0, (len(body)-8)/12)
	ts := int64(binary.BigEndian.Uint64(body[:8]))

	for pos := 8; pos < len(body); {
		if pos+12 > len(body) {
			return nil, fmt.Errorf("truncated metric payload at pos %d", pos)
		}

		result := &Metric{
			Timestamp: ts,
			WatcherID: watcherId,
		}

		metric := binary.BigEndian.Uint32(body[pos : pos+4])

		if meta, ok := validMetrics[metric]; ok {
			if meta.Group != GroupFlat {
				return nil, fmt.Errorf("invalid flat metric type: %d", metric)
			}
			switch meta.ValueType {
			case Float64Metric:
				result.Type = metric
				result.Value = math.Float64frombits(binary.BigEndian.Uint64(body[pos+4 : pos+12]))

				pos += 12
			case Uint64Metric:
				result.Type = metric
				result.Value = binary.BigEndian.Uint64(body[pos+4 : pos+12])

				pos += 12
			default:
				return nil, fmt.Errorf("unsupported metric type: %d", metric)
			}

		} else {
			return nil, fmt.Errorf("invalid metric type: %d", metric)
		}
		values = append(values, *result)
	}
	return values, nil
}

func parseDiskMetrics(watcherId *string, body []byte) ([]Metric, error) {
	if len(body) < 4+1+8+12 {
		return nil, fmt.Errorf("invalid disk payload size: %d", len(body))
	}

	deviceLen := int(binary.BigEndian.Uint32(body[:4]))
	if deviceLen <= 0 || deviceLen > len(body)-12 {
		return nil, fmt.Errorf("invalid disk device length: %d", deviceLen)
	}

	pos := 4
	device := string(body[pos : pos+deviceLen])
	if strings.TrimSpace(device) == "" {
		return nil, fmt.Errorf("empty disk device name")
	}
	pos += deviceLen

	if pos+8 > len(body) {
		return nil, fmt.Errorf("disk payload missing timestamp")
	}
	ts := int64(binary.BigEndian.Uint64(body[pos : pos+8]))
	pos += 8

	if (len(body)-pos)%12 != 0 {
		return nil, fmt.Errorf("invalid disk metrics size: %d", len(body)-pos)
	}

	values := make([]Metric, 0, (len(body)-pos)/12)
	for ; pos < len(body); pos += 12 {
		metricType := binary.BigEndian.Uint32(body[pos : pos+4])
		meta, ok := validMetrics[metricType]
		if !ok || meta.Group != GroupDisk {
			return nil, fmt.Errorf("invalid disk metric type: %d", metricType)
		}
		if meta.ValueType != Uint64Metric {
			return nil, fmt.Errorf("unsupported disk metric value type: %d", meta.ValueType)
		}

		values = append(values, Metric{
			WatcherID: watcherId,
			Timestamp: ts,
			Type:      metricType,
			Value:     binary.BigEndian.Uint64(body[pos+4 : pos+12]),
			Device:    &device,
		})
	}

	return values, nil
}

func parseFilesystemMetrics(watcherId *string, body []byte) ([]Metric, error) {
	if len(body) < 4+1+4+1+8+12 {
		return nil, fmt.Errorf("invalid filesystem payload size: %d", len(body))
	}

	pos := 0
	mountLen := int(binary.BigEndian.Uint32(body[pos : pos+4]))
	pos += 4
	if mountLen <= 0 || pos+mountLen > len(body) {
		return nil, fmt.Errorf("invalid mount path length: %d", mountLen)
	}
	mountPath := string(body[pos : pos+mountLen])
	if strings.TrimSpace(mountPath) == "" {
		return nil, fmt.Errorf("empty mount path")
	}
	pos += mountLen

	if pos+4 > len(body) {
		return nil, fmt.Errorf("filesystem payload missing fs type length")
	}
	fstypeLen := int(binary.BigEndian.Uint32(body[pos : pos+4]))
	pos += 4
	if fstypeLen <= 0 || pos+fstypeLen > len(body) {
		return nil, fmt.Errorf("invalid filesystem type length: %d", fstypeLen)
	}
	fstype := string(body[pos : pos+fstypeLen])
	if strings.TrimSpace(fstype) == "" {
		return nil, fmt.Errorf("empty filesystem type")
	}
	pos += fstypeLen

	if pos+8 > len(body) {
		return nil, fmt.Errorf("filesystem payload missing timestamp")
	}
	ts := int64(binary.BigEndian.Uint64(body[pos : pos+8]))
	pos += 8

	if (len(body)-pos)%12 != 0 {
		return nil, fmt.Errorf("invalid filesystem metrics size: %d", len(body)-pos)
	}

	values := make([]Metric, 0, (len(body)-pos)/12)
	for ; pos < len(body); pos += 12 {
		metricType := binary.BigEndian.Uint32(body[pos : pos+4])
		meta, ok := validMetrics[metricType]
		if !ok || meta.Group != GroupFS {
			return nil, fmt.Errorf("invalid filesystem metric type: %d", metricType)
		}

		var value any
		switch meta.ValueType {
		case Float64Metric:
			value = math.Float64frombits(binary.BigEndian.Uint64(body[pos+4 : pos+12]))
		case Uint64Metric:
			value = binary.BigEndian.Uint64(body[pos+4 : pos+12])
		default:
			return nil, fmt.Errorf("unsupported filesystem metric value type: %d", meta.ValueType)
		}

		values = append(values, Metric{
			WatcherID: watcherId,
			Timestamp: ts,
			Type:      metricType,
			Value:     value,
			MountPath: &mountPath,
			FSType:    &fstype,
		})
	}

	return values, nil
}
