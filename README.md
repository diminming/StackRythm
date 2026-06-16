# StackRythm

StackRythm的目标是成为一个全自研的监控系统，实现全栈、全链路监控。

## 简介

以第一性原理为核心设计的简洁、易用且高性能的监控系统。

当前仓库已经具备一个最小可运行的监控链路：

1. `watcher/linux` 负责在 Linux 主机上采集指标。
2. `server` 负责接收 watcher 上报的二进制数据流。
3. `server` 将解析后的指标写入 MongoDB。
4. `common` 维护采集端与服务端共享的指标编号定义。

当前实现重点放在“采集 -> 传输 -> 解析 -> 入库”这条链路，适合作为后续告警、查询、展示和链路分析能力的基础。

仓库内的模块划分如下：

- `common`：公共常量与指标定义。
- `server`：基于 `gnet` 的高性能 TCP 接收服务，负责协议解析和持久化。
- `watcher/linux`：基于 `gopsutil` 的 Linux 指标采集器，负责周期性采集并上报。

当前默认运行方式：

```bash
# 启动服务端
cd server
go run .

# 启动 Linux watcher
cd ../watcher/linux
go run . --mgr_addr 127.0.0.1 --mgr_port 2416 --watcher_id demo-node
```

服务端默认读取 `server/config.json`，也支持通过环境变量 `STACKRYTHM_CONFIG` 指定配置文件路径。

## 设计功能

收集、计算和展示包括主机、虚拟机、容器和数据链路层面的各个指标与日志信息。

结合当前代码实现，项目已经完成的是主机侧基础指标采集与服务端入库链路；展示层、告警层和更复杂的分析能力仍在后续建设范围内。

### 指标收集

#### Linux

当前已经实现 Linux 主机级指标采集，采集周期由各监控器内部定义，数据通过自定义二进制协议上报到服务端。

已落地的指标类别包括：

- CPU 使用率指标
- 内存使用情况指标
- 系统负载指标
- 磁盘 I/O 指标
- 文件系统容量与 inode 指标

##### CPU

1. 用户态（User）使用率
2. 内核态（Kernel）使用率
3. 空闲（IDLE）率
4. IO等待（IO Wait）率
5. Nice 使用率
6. IRQ 使用率
7. SoftIRQ 使用率
8. Steal 使用率
9. Guest 使用率
10. Guest Nice 使用率

##### 内存

1. 已用容量
2. 可用容量
3. 总容量
4. 使用率
5. 空闲容量
6. Buffers
7. Cached
8. Dirty / WriteBack / WriteBackTmp
9. Shared / Slab / SReclaimable / SUnreclaim
10. SwapTotal / SwapFree / SwapCached
11. CommitLimit / CommittedAS
12. HugePagesTotal / HugePagesFree / HugePagesRsvd / HugePagesSurp / HugePageSize
13. VmallocTotal / VmallocUsed / VmallocChunk
14. Inactive 页面相关衍生信息可继续在此基础上扩展

除上述 CPU 和内存指标外，当前实现还包含以下 Linux 指标：

- Load Average：1 分钟、5 分钟、15 分钟负载。
- Disk I/O：按设备维度采集读写次数、合并次数、读写字节数、读写耗时、I/O 正在处理数、I/O 总耗时、加权 I/O 耗时。
- Filesystem：按挂载点维度采集总容量、可用容量、已用容量、使用率、inode 总数、已用 inode、空闲 inode、inode 使用率。

### 日志收集

当前仓库尚未实现日志采集链路。现阶段协议、服务端队列和存储抽象已具备扩展基础，后续可在现有 watcher/server 架构下增加日志消息类型、日志分片与检索索引能力。

### 进程信息收集

当前仓库尚未实现进程级信息采集。后续可以在 Linux watcher 中继续扩展进程枚举、进程资源消耗、命令行、父子关系以及生命周期事件采集能力。

### TCP连接信息收集

当前仓库尚未实现 TCP 连接采集。后续可增加连接状态、监听端口、远端地址、连接归属进程等信息的采集与建模。

### 网络流量分析

当前仓库尚未实现网络流量分析能力。若继续沿用当前架构，可在 watcher 侧增加网卡统计、连接追踪、eBPF 或抓包能力，在 server 侧补充聚合与存储模型。

### 进程堆栈分析

当前仓库尚未实现进程堆栈分析能力。这部分通常需要更底层的内核接口、perf/eBPF 或语言运行时采样支持，适合作为后续高级诊断能力建设。

## 设计方案

### 架构

当前代码对应的最小架构如下：

```mermaid
flowchart LR
    A[Linux Host] --> B[watcher/linux]
    B -->|SR 二进制协议 / TCP| C[server]
    C --> D[metrics_parser]
    D --> E[(MongoDB)]
```

各部分职责：

- `watcher/linux`：周期性采集主机指标，按预定义指标编号编码成二进制消息。
- `server`：基于 `gnet` 接收 TCP 字节流，完成包边界识别、CRC32 校验和消息入队。
- `metrics_parser`：按照不同指标分组格式解析 flat、disk、filesystem 三类负载。
- `MongoStore`：将解析后的指标统一写入 MongoDB 的 `metrics` 集合。

当前服务端默认监听地址为 `tcp://:2416`。

MongoDB 关键配置项如下：

```json
{
  "server": {
    "addr": "tcp://:2416",
    "multicore": true,
    "batch": 10,
    "queueSize": 1000
  },
  "storage": {
    "mongodb": {
      "uri": "mongodb://stackrythm_writer:YourPassword@localhost:27017",
      "database": "stackrythm",
      "appName": "stackrythm-server",
      "maxPoolSize": 100,
      "connectTimeoutSeconds": 10,
      "operationTimeoutSeconds": 5
    }
  }
}
```

### 协议

基于字节流（byte stream）设计，没有边界，只需要保证顺序。
可充分利用网络环境，在复杂环境下更高效。
传输成本和解析成本都很低，

当前 watcher 与 server 已实际使用该协议进行通信。服务端会按如下顺序解析消息，并在尾部执行 CRC32 校验：

1. 固定魔数 `SR`，用于快速识别合法消息。
2. `watch_id` 长度，4 字节大端序无符号整数。
3. `watch_id` 内容，通常用于标识主机或采集节点。
4. 时间戳，8 字节大端序毫秒时间戳。
5. 消息体长度，8 字节大端序无符号整数。
6. 消息体内容，当前支持三类格式：flat、disk、filesystem。
7. CRC32，4 字节，用于校验包完整性。

其中：

- flat 格式用于 CPU、内存、负载等主机级指标。
- disk 格式在消息体前缀携带设备名，适合磁盘 I/O 指标。
- filesystem 格式在消息体前缀携带挂载点和文件系统类型，适合容量与 inode 指标。

消息体本身继续采用“指标编号 + 指标值”的紧凑编码方式：

- 指标编号：4 字节大端序无符号整数。
- 指标值：8 字节，按指标类型解释为 `uint64` 或 `float64`。

这种设计的优点是：

- 采集端与服务端只需共享一份指标编号定义。
- 服务端可按编号快速分流与解析。
- 扩展新指标时，只需新增指标编号与对应解析规则。

```plain text
1 byte = 8 bit

 S R len(watch_id)   watch_id  timestamp len(body)                          msg                            check_num  

|----------------------header----------------------|----------------------msg_body-----------------------|---CRC32---|

|-2-|------4------|--watch_id--|---8---|-----8-----|--------------------len(msg_body)--------------------|-----4-----|
```
