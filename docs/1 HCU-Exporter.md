## 1.1 概述

HCU-Exporter提供 HCU/vHCU 设备的监控指标，支持 Prometheus 集成。通过 HCU-Exporter，用户可以实时监控 HCU/vHCU 的温度、功耗、显存使用率等关键指标，确保设备的健康运行。

HCU-Exporter 通过 HTTP 接口暴露监控指标，默认端口为 16080，默认路径为 `/metrics`，可通过 `http://hostname:16080/metrics` 访问。指标以 Prometheus 文本格式提供。下表使用内部名称。`RESOURCE_PREFIX` 中的 `*cu` 表示产品族前缀，`*` 代表任意字符。`RESOURCE_PREFIX=hcu` 时导出名与内部名相同；换成其他产品族前缀后，导出名的 `hcu_` / `vhcu_` 会跟着改写。`METRICS_DEFINE` 的 key 使用改写后的名称，例如前缀为 `*cu` 时写 `*cu_ce_count`，列出的名字优先。指标名称和指标含义如下：

表 1.1 HCU-Exporter 监控指标

下表使用内部指标名。高成本指标默认约 1s 窗口，采样类窗口由 `SAMPLE_DURATION_MS`（或 `--sample-duration-ms`）控制，默认 1000。

| 指标名称                         | 指标含义                                                                                                    |
|----------------------------------|-------------------------------------------------------------------------------------------------------------|
| hcu_temp                         | 当前温度（℃），`Temperature`，传感器为 edge                                                                 |
| hcu_power_usage                  | 当前平均功耗（W）                                                                                           |
| hcu_powercap                     | 当前功耗上限（W），`MaxPower`                                                                               |
| hcu_powercap_range_max           | 可配置功耗范围上限（W）                                                                                     |
| hcu_powercap_range_min           | 可配置功耗范围下限（W）                                                                                     |
| hcu_sclk                         | 当前核心时钟（MHz）                                                                                         |
| hcu_mclk                         | 当前显存时钟（MHz）                                                                                         |
| hcu_sclk_max                     | GFX 最大时钟（MHz）                                                                                         |
| hcu_mclk_max                     | 显存最大时钟（MHz）                                                                                         |
| hcu_overdrive                    | GFX Overdrive 档位（%）                                                                                     |
| hcu_memory_overdrive             | 显存 Overdrive 档位（%）                                                                                    |
| hcu_voltage_mv                   | 当前电压（mV）                                                                                              |
| hcu_utilizationrate              | 设备忙碌百分比，`HCUUse`；低成本                                                                            |
| hcu_util_percent                 | 最近约 1s 的设备忙碌百分比，`DevBusyPercent`；高成本                                                        |
| hcu_cu_usage                     | CU 利用率，`HCUCuUsage`；高成本，采集耗时约 1s                                                              |
| hcu_sampled_usage                | 采样窗口内 HCU 活跃时间占比，`HCUSampledUsage`；高成本，按接口返回值原样导出                                |
| hcu_cu_sampled_usage             | 采样窗口内 CU 平均利用率，`HCUCUSampledUsage`；高成本，按接口返回值原样导出                                 |
| hcu_wave_sampled_usage           | 采样窗口内 Wave 平均利用率，`HCUWaveSampledUsage`；高成本，按接口返回值原样导出                             |
| hcu_cu_util                      | 与 `hcu_cu_sampled_usage` 同一次 `HCUCUSampledUsage` 调用写入的同一数值                                     |
| hcu_wave_util                    | 与 `hcu_wave_sampled_usage` 同一次 `HCUWaveSampledUsage` 调用写入的同一数值                                 |
| hcu_se_usage                     | Shader Engine 瞬时利用率，按 `se_id` 分引擎输出，`HCUSEUsage`                                               |
| hcu_usedmemory_bytes             | 已用显存（bytes）                                                                                           |
| hcu_memorycap_bytes              | 显存总量（bytes）                                                                                           |
| hcu_available_memory_bytes       | 可用显存（bytes），总量减已用量                                                                             |
| hcu_vram_percent                 | 显存忙碌时间百分比，`MemoryPercent`                                                                         |
| hcu_memory_remaining             | 剩余可分配显存，`DeviceRemainingInfo`                                                                       |
| hcu_meminfo_used_bytes           | 分类型已用内存（bytes），标签 `mem_type` 为 `vram` / `vis_vram` / `gtt`                                     |
| hcu_meminfo_total_bytes          | 分类型内存总量（bytes），标签 `mem_type` 同上                                                               |
| hcu_bad_pages                    | 保留页数量，标签 `page_status` 为 `reserved` / `pending` / `unreservable` / `total`，无法识别时为 `unknown` |
| hcu_compute_unit_count           | 计算单元总数                                                                                                |
| hcu_compute_unit_remaining_count | 剩余可分配计算单元                                                                                          |
| hcu_temp_mem                     | 显存温度（℃），`MemoryTemperature`                                                                          |
| hcu_temp_board                   | 板卡边缘温度（℃），`BoardTemperature`，与 `hcu_temp` 同为 edge 传感器                                       |
| hcu_sensor_temp                  | 传感器当前温度（℃）；`sensor_type` 为 `edge` / `junction` / `mem` / `core`                                  |
| hcu_sensor_temp_max              | 上述四路传感器温度上限（℃）                                                                                 |
| hcu_sensor_temp_critical         | 上述四路传感器临界温度（℃）                                                                                 |
| hcu_temp_edge_current            | edge 当前温度（℃），`GetTempByMetric` + `RSMI_TEMP_CURRENT`                                                 |
| hcu_temp_edge_critical           | edge 临界温度（℃），`GetTempByMetric` + `RSMI_TEMP_CRITICAL`                                                |
| hcu_temp_edge_emergency          | edge 紧急温度（℃），`GetTempByMetric` + `RSMI_TEMP_EMERGENCY`                                               |
| hcu_throttle                     | 降频标志（1=生效）；`throttle_type` 为 `thermal` / `power` / `slowdown` / `board_limit`                     |
| hcu_fan_level                    | 风扇档位                                                                                                    |
| hcu_fan_percent                  | 风扇转速占最大转速的百分比                                                                                  |
| hcu_fan_rpm                      | 风扇转速（RPM）                                                                                             |
| hcu_perf_level                   | 当前性能档位；值为 1，档位名在标签 `level`                                                                  |
| hcu_pciebw_mb                    | PCIe 发送与接收带宽之和（MB/s；高成本，约 1s 窗口）                                                         |
| hcu_pcie_sent_mb                 | PCIe 发送带宽（MB/s；高成本）                                                                               |
| hcu_pcie_receive_mb              | PCIe 接收带宽（MB/s；高成本）                                                                               |
| hcu_pcie_width                   | 当前协商的 PCIe 链路宽度（lane 数）                                                                         |
| hcu_pcie_clock                   | 当前协商的 PCIe 传输速率，取 `DevPciBandwidth` 当前档位                                                     |
| hcu_pcie_replay_count            | PCIe 重放计数                                                                                               |
| hcu_ce_count                     | 可纠正 ECC 错误计数，按 `block_type` 分块输出                                                               |
| hcu_ue_count                     | 不可纠正 ECC 错误计数，按 `block_type` 分块输出                                                             |
| hcu_ce_count_total               | 全部 ECC block 的可纠正错误合计                                                                             |
| hcu_ue_count_total               | 全部 ECC block 的不可纠正错误合计                                                                           |
| hcu_ecc_enabled                  | ECC 已启用 block 的位图                                                                                     |
| hcu_ras_block_enabled            | RAS block 是否启用（1=ENABLED），标签 `block_type`                                                          |
| hcu_membank_ecc                  | 显存 bank 级 ECC 数值字段；标签 `bank`、`field`。解析不到数值时 `field=present` 且值为 1                    |
| hcu_df_bw_read                   | DF 读带宽（GB/s；中成本）                                                                                   |
| hcu_df_bw_write                  | DF 写带宽（GB/s；中成本）                                                                                   |
| hcu_df_bw_read_write             | DF 读写总带宽（GB/s；中成本）                                                                               |
| hcu_umc_bw_read                  | 全部 UMC 通道读带宽之和                                                                                     |
| hcu_umc_bw_write                 | 全部 UMC 通道写带宽之和                                                                                     |
| hcu_umc_bw_read_write            | 全部 UMC 通道读写带宽之和                                                                                   |
| hcu_umc_chan_bw_read             | 单个 UMC 通道读带宽，标签 `chan_id`                                                                         |
| hcu_umc_chan_bw_write            | 单个 UMC 通道写带宽，标签 `chan_id`                                                                         |
| hcu_umc_chan_bw_read_write       | 单个 UMC 通道读写带宽，标签 `chan_id`                                                                       |
| hcu_hylink_send                  | Hylink 发送带宽；未开明细时 `link_id=all` 为各链路之和，`HYLINK_DETAIL=true` 时另输出每条链路               |
| hcu_hylink_recv                  | Hylink 接收带宽；`link_id` 规则同 `hcu_hylink_send`                                                         |
| hcu_hylink_send_recv             | 未开明细时 `link_id=all` 当前写入接收带宽合计；开启明细后每条链路为该链路发送与接收之和                     |
| hcu_xhcl_bw                      | XHCL 带宽，标签 `link_id` 与 `direction`（`recv` / `send`）；中成本                                         |
| hcu_xhcl_link_up                 | XHCL/HSL 链路是否 UP（1=UP），标签 `link_id`                                                                |
| hcu_xhcl_link_state              | XHCL/HSL 原始链路状态值，标签 `link_id`                                                                     |
| hcu_xhcl_error_status            | XHCL/HSL 错误状态码                                                                                         |
| hcu_link_accessible              | 到目标设备的 P2P 是否可达（1=可达），标签 `dst_minor_number`                                                |
| hcu_encrypted_status             | 加密虚拟机状态（1=启用）                                                                                    |
| hcu_node_id                      | KFD node ID                                                                                                 |
| hcu_numa_node                    | 设备所在 NUMA node                                                                                          |
| hcu_numa_affinity                | 设备 NUMA affinity                                                                                          |
| hcu_health_status                | 综合健康状态；Healthy 为 1，其余为 0。状态字符串在标签 `health`；中成本                                     |
| hcu_process_vram_used_bytes      | 进程显存占用（bytes），标签 `pid`、`process_name`；中成本                                                   |
| hcu_process_sdma_used            | 进程 SDMA 占用，`ProcessHCUInfo`                                                                            |
| hcu_process_cu_occupancy         | 进程 CU 占用，取 `ProcessHCUInfo` 的 `CuOccupancy`                                                          |
| hcu_process_pasid                | 进程 PASID                                                                                                  |
| hcu_process_hcu_percent          | 进程 HCU 占用；当前与 `hcu_process_cu_occupancy` 同取 `CuOccupancy`                                         |
| hcu_process_vram_usage_rate      | 进程显存占该卡显存总量的百分比                                                                              |
| vhcu_count                       | 该物理卡上的 vHCU 数量                                                                                      |
| vhcu_temp                        | vHCU 所在物理卡的温度（℃）                                                                                  |
| vhcu_sclk                        | vHCU 所在物理卡的核心时钟（MHz）                                                                            |
| vhcu_utilizationrate             | vHCU 利用率，`VDevBusyPercent`                                                                              |
| vhcu_usedmemory_bytes            | vHCU 已用显存（bytes）                                                                                      |
| vhcu_usedmemory_percent          | vHCU 已用显存除以该 vHCU 显存总量，取值 0~1                                                                 |

HCU-Exporter 暴露的指标附带标签（Labels），用于区分不同的 HCU 实例、设备或其它上下文信息。以下是标签及其含义：

表 1.2 HCU-Exporter 监控指标标签

物理卡指标默认带前 8 个通用标签。未关联到 Pod 时，`hcu_pod_namespace`、`hcu_pod_name`、`container` 为空字符串。vHCU 指标不带 `pcieBus_number`，并额外带 `vhcu_*` 标签。`RESOURCE_PREFIX` 不为 `hcu` 时，以 `hcu_` / `vhcu_` 开头的标签名会改写。前缀为 `*cu` 时，`hcu_pod_name` 变为 `*cu_pod_name`，`vhcu_minor_number` 变为 `v*cu_minor_number`。`LABEL_DEFINE` 可再改显示名。

| 标签               | 标签含义                                                                           | 出现位置                                                                                             |
|--------------------|------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------|
| device_id          | 设备序列号。物理卡取 `DeviceInfo.DeviceId`，vHCU 取所在物理卡的 `GetDeviceId`      | 全部指标                                                                                             |
| minor_number       | 物理卡设备号，`DvInd`                                                              | 全部指标                                                                                             |
| name               | 设备名称。物理卡为 `DevTypeName`，vHCU 为 `VDeviceInfo.Name`                       | 全部指标                                                                                             |
| node               | 节点名。优先取环境变量 `NODE_NAME`，否则读取 `/etc/hostname`                       | 全部指标                                                                                             |
| pcieBus_number     | 物理卡 PCIe 总线号                                                                 | 物理卡指标                                                                                           |
| hcu_pod_namespace  | 占用该设备的 Pod 所在 namespace                                                    | 全部指标                                                                                             |
| hcu_pod_name       | 占用该设备的 Pod 名                                                                | 全部指标                                                                                             |
| container          | 占用该设备的容器名，含 Init 容器                                                   | 全部指标                                                                                             |
| block_type         | ECC / RAS 的 block 名                                                              | `hcu_ce_count`、`hcu_ue_count`、`hcu_ras_block_enabled`                                              |
| link_id            | 链路号。Hylink 汇总值为 `all`；明细和 XHCL 指标为具体链路号                        | `hcu_hylink_*`、`hcu_xhcl_link_up`、`hcu_xhcl_link_state`、`hcu_xhcl_bw`                             |
| se_id              | Shader Engine 编号                                                                 | `hcu_se_usage`                                                                                       |
| sensor_type        | 温度传感器：`edge`、`junction`、`mem`、`core`                                      | `hcu_sensor_temp`、`hcu_sensor_temp_max`、`hcu_sensor_temp_critical`                                 |
| throttle_type      | 降频类型：`thermal`、`power`、`slowdown`、`board_limit`                            | `hcu_throttle`                                                                                       |
| dst_minor_number   | P2P 对端物理卡设备号                                                               | `hcu_link_accessible`                                                                                |
| bank               | 显存 bank 名                                                                       | `hcu_membank_ecc`                                                                                    |
| field              | 该 bank 的 ECC 数值字段名；无数值字段时为 `present`                                | `hcu_membank_ecc`                                                                                    |
| level              | 当前性能档位名                                                                     | `hcu_perf_level`                                                                                     |
| pid                | 进程 PID                                                                           | `hcu_process_*`                                                                                      |
| process_name       | 进程名；空名时为 `unknown`                                                         | `hcu_process_*`                                                                                      |
| mem_type           | 内存类型：`vram`、`vis_vram`、`gtt`                                                | `hcu_meminfo_used_bytes`、`hcu_meminfo_total_bytes`                                                  |
| page_status        | 保留页状态：`reserved`、`pending`、`unreservable`、`total`，无法识别时为 `unknown` | `hcu_bad_pages`                                                                                      |
| chan_id            | UMC 通道号                                                                         | `hcu_umc_chan_bw_*`                                                                                  |
| direction          | XHCL 带宽方向：`recv` 或 `send`                                                    | `hcu_xhcl_bw`                                                                                        |
| health             | `HCUHealthCheck` 返回的状态字符串，空值记为 `Unknown`                              | `hcu_health_status`                                                                                  |
| vhcu_minor_number  | vHCU 设备号，`VdvInd`                                                              | `vhcu_temp`、`vhcu_sclk`、`vhcu_utilizationrate`、`vhcu_usedmemory_bytes`、`vhcu_usedmemory_percent` |
| vhcu_computer_unit | 该 vHCU 的计算单元数量                                                             | 同上                                                                                                 |
| vhcu_memory_cap    | 该 vHCU 的显存容量（bytes）                                                        | 同上                                                                                                 |

## 1.2 安装部署

HCU-Exporter 支持裸机、Docker 和 Kubernetes 部署。部署文件位于仓库 `deployment/` 目录：静态清单为 `deployment/static/hcu-exporter.yaml`，Helm Chart 为 `deployment/helm/hcu-exporter/`，Docker 启动脚本为 `deployment/docker/hcu-exporter-start.sh`。镜像可以从[光源镜像仓库](https://developer.sourcefind.cn/servicelist)拉取，当前清单使用 `harbor.sourcefind.cn:5443/hcu/admin/base/hcu-exporter:v3.0.3`。

运行前需要 Linux 环境，并已安装 HCU 驱动（建议版本不低于 6.2.26）。动态库 `libhydmi.so` 随驱动提供，`librocm_smi64.so` 随 DTK 提供，或放在 `/opt/hyhal/lib`。手动指定库路径时：

```bash
export LD_LIBRARY_PATH=$LD_LIBRARY_PATH:/opt/hyhal/lib
```

容器部署时挂载宿主机的 `/opt/hyhal`。默认监听端口为 16080，指标路径为 `/metrics`。

### 1.2.1 裸机部署

```bash
./hcu-exporter --port 16080
```

多卡或较短的 Prometheus 抓取间隔建议降低采集档位：

```bash
./hcu-exporter --port 16080 --metrics-level=medium
```

不需要关联 Kubernetes Pod 信息时：

```bash
./hcu-exporter --port 16080 --connect-k8s=false
```

启动后检查指标：

```bash
curl localhost:16080/metrics
```

命令行参数与环境变量一一对应，命令行优先。完整参数可用 `./hcu-exporter -h` 查看。

### 1.2.2 容器部署

Docker 部署前如 `/etc/vdev` 不存在，先创建该目录。裸机容器场景设置 `CONNECT_K8S=false`：

```bash
mkdir -p /etc/vdev

docker run --name hcu-exporter -d --privileged \
  --device=/dev/kfd \
  --device=/dev/mkfd \
  --device=/dev/dri \
  -v /etc/hostname:/etc/hostname \
  -v /etc/vdev:/etc/vdev \
  -v /opt/hyhal:/opt/hyhal \
  -p 16080:16080 \
  -e CONNECT_K8S=false \
  -e METRICS_LEVEL=low \
  harbor.sourcefind.cn:5443/hcu/admin/base/hcu-exporter:v3.0.3
```

也可以在镜像名后追加命令行参数，效果与环境变量相同：

```bash
docker run --name hcu-exporter -d --privileged \
  --device=/dev/kfd --device=/dev/mkfd --device=/dev/dri \
  -v /etc/hostname:/etc/hostname -v /etc/vdev:/etc/vdev -v /opt/hyhal:/opt/hyhal \
  -p 16080:16080 -e CONNECT_K8S=false \
  harbor.sourcefind.cn:5443/hcu/admin/base/hcu-exporter:v3.0.3 \
  --metrics-level=low --pulse=5
```

仓库提供的启动脚本支持 `ALLOWED_IPS`、`CONNECT_K8S`、`METRICS_LEVEL` 和 `SAMPLE_DURATION_MS`：

```bash
export CONNECT_K8S=false
export METRICS_LEVEL=medium
./deployment/docker/hcu-exporter-start.sh
```

容器启动后，通过 `http://localhost:16080/metrics` 获取指标。

### 1.2.3 Kubernetes 部署

Kubernetes 集群使用 DaemonSet，在每个 HCU 节点上运行一个 HCU-Exporter。

**静态清单**

```bash
kubectl apply -f deployment/static/hcu-exporter.yaml
```

清单包含 DaemonSet、Service、ServiceAccount 和 RBAC，默认行为如下：

- `nodeSelector` 为 `hygon.com/hcu: "true"`，只调度到 HCU 节点
- `hostNetwork: true`，并挂载 `/var/lib/kubelet`、`/dev`、`/etc/hostname`、`/etc/vdev`、`/opt/hyhal`
- Pod 带有 Prometheus 自动发现注解 `prometheus.io/scrape`、`prometheus.io/port`、`prometheus.io/path`
- 清单中的 `METRICS_LEVEL` 为 `low`。程序自身默认档位是 `high`

自定义端口时，同时修改 DaemonSet 的 `containerPort`、`hostPort`、注解 `prometheus.io/port`，以及 Service 的 `port`。

**Helm Chart**

静态清单部署在 `kube-system`。Helm 安装时指定同一命名空间，后面的验证命令才能看到 Pod：

```bash
helm install hcu-exporter ./deployment/helm/hcu-exporter -n kube-system
```

通过 `values.yaml` 调整镜像、环境变量和 Service 端口。Chart 默认 `metricsLevel` 为 `high`，与静态清单中的 `low` 不同。`connectK8s=true` 时，Chart 会挂载 Kubelet 目录并创建读取 Pod 的 RBAC。设为 `false` 时跳过这些 K8s 配置。

`values.yaml` 中的 `hcuExporterListen` 会改进程监听端口，Service 的 `port` 也会跟着 values 变化。当前模板里 DaemonSet 的 `containerPort`、`hostPort` 和注解 `prometheus.io/port` 固定为 `16080`。修改监听端口时，需要同步改这三处。

#### 节点标签前缀

DaemonSet 的 `nodeSelector` 默认匹配 `hygon.com/hcu: "true"`。该标签键来自 k8s-hcu-label-node 的 `LABEL_PREFIX`，默认值就是 `hygon.com/hcu`。如果 label-node 把 `LABEL_PREFIX` 改成了其他值，节点上不会出现 `hygon.com/hcu`，DaemonSet 的期望副本数会变成 0，exporter Pod 不会被创建。

排查时确认三处是否一致：

```bash
# label-node 实际写入的标签键；该环境变量未设置时使用默认值 hygon.com/hcu
kubectl -n kube-system get ds hcu-label-node -o jsonpath='{.spec.template.spec.containers[0].env[?(@.name=="LABEL_PREFIX")].value}'
# 节点上的全部标签。按 label-node 实际使用的 LABEL_PREFIX 查找对应键
kubectl get node <node> --show-labels
# exporter DaemonSet 的期望副本数；为 0 表示选择器没有匹配到节点
kubectl -n kube-system get ds hcu-exporter
```

修改了 `LABEL_PREFIX` 时，同步修改选择器：

| 部署方式 | 需要修改的位置                                                    |
|----------|-------------------------------------------------------------------|
| 静态清单 | `deployment/static/hcu-exporter.yaml` 中 `nodeSelector` 的键      |
| Helm     | `deployment/helm/hcu-exporter/values.yaml` 中 `nodeSelector` 的键 |

`RESOURCE_PREFIX` 与节点标签是两套配置。`RESOURCE_PREFIX` 需要与 device-plugin 一致，默认 `hcu`，用于匹配扩展资源名，并改写导出指标名和带产品族前缀的 Label。`*cu` 中的 `*` 表示任意字符。前缀为 `*cu` 时，导出名形如 `*cu_ce_count`、`v*cu_utilizationrate`，Label 形如 `*cu_pod_name`。`METRICS_DEFINE` 和 `LABEL_DEFINE` 的 key 使用改写后的名称，此时写 `*cu_ce_count`、`*cu_pod_name`。`ENABLE_METRICS` 仍使用内部名，例如 `hcu_temp`。节点标签只由 label-node 的 `LABEL_PREFIX` 决定。

#### 部署验证

查看 Pod 是否已在 HCU 节点上运行：

```bash
kubectl get pod -n kube-system -owide | grep hcu-exporter
```

如下输出表示 HCU-Exporter 已经部署成功：

```
[root@localhost ~]# kubectl get pod -n kube-system -owide | grep hcu-exporter
hcu-exporter-6fxfx                         1/1     Running   1 (7d20h ago)   24d    192.168.100.200   worker-200   <none>           <none>
hcu-exporter-jh7tj                         1/1     Running   0               40d    192.168.100.183   worker-183   <none>           <none>
```

DaemonSet 已绑定 Service。在节点上查看指标：

```bash
curl localhost:16080/metrics
```

如下输出表示指标已经正常暴露。示例包含温度、CU 利用率、vHCU 利用率和进程指标：

```
## HELP hcu_temp hcu metrics of gauge
# TYPE hcu_temp gauge
hcu_temp{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker"} 46
# HELP hcu_cu_usage HCU instantaneous CU usage rate (percent)
# TYPE hcu_cu_usage gauge
hcu_cu_usage{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="",hcu_pod_name="",container=""} 85
# HELP vhcu_utilizationrate vhcu metrics of gauge
# TYPE vhcu_utilizationrate gauge
vhcu_utilizationrate{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",hcu_pod_namespace="default",hcu_pod_name="inference",container="app",vhcu_minor_number="1",vhcu_computer_unit="8",vhcu_memory_cap="17179869184"} 72
# HELP hcu_process_vram_used_bytes Process VRAM USED in bytes
# TYPE hcu_process_vram_used_bytes gauge
hcu_process_vram_used_bytes{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 2147483648
# HELP hcu_process_sdma_used Process SDMA USED
# TYPE hcu_process_sdma_used gauge
hcu_process_sdma_used{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 1024
# HELP hcu_process_cu_occupancy Process CU occupancy from ProcessHCUInfo
# TYPE hcu_process_cu_occupancy gauge
hcu_process_cu_occupancy{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 64
# HELP hcu_process_pasid Process address space ID (PASID) from ProcessHCUInfo
# TYPE hcu_process_pasid gauge
hcu_process_pasid{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 7
# HELP hcu_process_hcu_percent Process HCU(%) usage
# TYPE hcu_process_hcu_percent gauge
hcu_process_hcu_percent{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 87.5
# HELP hcu_process_vram_usage_rate Process VRAM usage rate percent derived from ProcessHCUInfo
# TYPE hcu_process_vram_usage_rate gauge
hcu_process_vram_usage_rate{device_id="T8R1380013061601",minor_number="0",name="K100",node="hcunode3",pcieBus_number="0000:f6:00.0",hcu_pod_namespace="default",hcu_pod_name="training-job",container="worker",pid="12345",process_name="python"} 25
...
```

## 1.3 配置参考

命令行参数与环境变量一一对应，**命令行优先级高于环境变量**。常用配置如下：

| 参数                   | 环境变量              | 默认值               | 说明                                                                                                                                         |
| ---------------------- | --------------------- | -------------------- |----------------------------------------------------------------------------------------------------------------------------------------------|
| `--pulse`              | `PULSE`               | `10`                 | 指标采集间隔（秒）                                                                                                                           |
| `--port`               | `HCU_EXPORTER_LISTEN` | `16080`              | HTTP 监听端口                                                                                                                                |
| `--metrics-level`      | `METRICS_LEVEL`       | `high`               | 按采集成本启用指标档位：`low` / `medium` / `high`，详见 1.3.1 节                                                                             |
| `--enable-metrics`     | `ENABLE_METRICS`      | 空                   | 逗号分隔的**内部指标名**列表；**非空时优先生效，覆盖** `--metrics-level`                                                                     |
| `--metrics-define`     | `METRICS_DEFINE`      | 空                   | JSON 映射：`RESOURCE_PREFIX` 改写后的指标名 → 导出展示名；**优先于**自动改写，详见 1.3.2 节                                                  |
| `--label-define`       | `LABEL_DEFINE`        | 空                   | JSON 映射：`RESOURCE_PREFIX` 改写后的 Label 名 → 展示名；**优先于**自动改写，详见 1.3.2 节                                                   |
| `--sample-duration-ms` | `SAMPLE_DURATION_MS`  | `1000`               | 采样类利用率指标的采样窗口时长（毫秒）。这些指标被启用后生效，包括 `high` 档，以及 `--enable-metrics` 显式打开这些指标时                       |
| `--kube-config`        | `KUBE_CONFIG`         | `/root/.kube/config` | Kubeconfig 路径；不存在时使用 InCluster 配置                                                                                                 |
| `--connect-k8s`        | `CONNECT_K8S`         | `true`               | 是否连接 K8s 采集 Pod 关联信息                                                                                                               |
| `--resource-prefix`    | `RESOURCE_PREFIX`     | `hcu`                | 产品族前缀，须与 device-plugin 一致：`hcu` / `*cu`。`*cu` 中的 `*` 表示任意字符。同时改写导出指标名与 Label 前缀                              |
| `--hylink-detail`      | `HYLINK_DETAIL`       | `false`              | 是否输出 Hylink 每条链路的明细指标                                                                                                           |
| `--ips`                | `ALLOWED_IPS`         | 空（不限制）         | 允许访问 `/metrics` 的 IP 或 CIDR，逗号分隔                                                                                                  |
| `--stderrthreshold`    | `LOG_THRESHOLD`       | `INFO`               | 日志级别：`INFO` / `WARNING` / `ERROR`                                                                                                       |
| `--log-verbose`        | `LOG_VERBOSE`         | `2`                  | 详细日志级别（0–10）                                                                                                                         |
| `--alsologtostderr`    | `LOG_OUTPUT`          | `true`               | 是否输出日志到 stderr                                                                                                                        |

**节点名称**：指标 `node` 标签优先读取环境变量 `NODE_NAME`（K8s 部署时由 Downward API 注入），否则读取 `/etc/hostname`。

**示例：按采集成本选用档位（二进制）**

```bash
# 仅低成本直接查询（推荐短 scrape 间隔 / 多卡节点）
./hcu-exporter --metrics-level=low --pulse=5

# 低成本 + DF/Hylink/进程/健康检查
./hcu-exporter --metrics-level=medium

# 全部指标（默认，含约 1s 窗口类）
./hcu-exporter --metrics-level=high

# 也可用环境变量（命令行优先）
export METRICS_LEVEL=medium
./hcu-exporter --port 16080 --connect-k8s=false
```

**示例：按采集成本选用档位（Docker）**

```bash
# 环境变量
docker run --name hcu-exporter -d --privileged \
  --device=/dev/kfd --device=/dev/mkfd --device=/dev/dri \
  -v /etc/hostname:/etc/hostname -v /etc/vdev:/etc/vdev -v /opt/hyhal:/opt/hyhal \
  -p 16080:16080 \
  -e CONNECT_K8S=false \
  -e METRICS_LEVEL=low \
  hcu-exporter:latest

# 或镜像后追加参数
docker run --name hcu-exporter -d --privileged \
  --device=/dev/kfd --device=/dev/mkfd --device=/dev/dri \
  -v /etc/hostname:/etc/hostname -v /etc/vdev:/etc/vdev -v /opt/hyhal:/opt/hyhal \
  -p 16080:16080 -e CONNECT_K8S=false \
  hcu-exporter:latest \
  --metrics-level=medium
```

**示例：精确指定指标（覆盖 metrics-level）**

```bash
./hcu-exporter \
  --enable-metrics=hcu_temp,hcu_utilizationrate,hcu_usedmemory_bytes \
  --ips=127.0.0.1,10.0.0.0/8
```

**示例：自定义指标名与 Label 名**

```bash
./hcu-exporter \
  --metrics-define='{"hcu_ce_count":"ce_count","hcu_compute_unit_count":"compute_unit_count"}' \
  --label-define='{"block_type":"b_type","hcu_pod_name":"pod_name","hcu_pod_namespace":"namespace","device_id":"uuid"}'
```

### 1.3.1 采集成本与 metrics-level

部分 DCGM / RSMI 接口为**采样窗口型**（需等待约 1 秒统计周期），另一些为**直接读取**。耗时参考来自 `hy-smi` 进程墙钟实测（含 CLI 开销）；exporter 经 cgo 直调通常略快，但窗口型等待行为相近。

档位为**累加**关系：`medium ⊇ low`，`high ⊇ medium`。默认 `high` 保持与历史「启用全部指标」行为一致。

| 档位     | 单卡额外等待粗估                                                                      | 适用场景                               | 包含内容                                                                                                 |
|----------|---------------------------------------------------------------------------------------|----------------------------------------|----------------------------------------------------------------------------------------------------------|
| `low`    | 通常数十毫秒量级（多项直接读取叠加）                                                  | 短 scrape 间隔、卡数多、只要核心运行态 | 温控 / 功耗 / 时钟 / 显存 / 瞬时利用率 `hcu_utilizationrate` / ECC / 风扇 / 拓扑 / UMC / vHCU 等直接查询 |
| `medium` | 在 low 基础上再增加约数十～数百毫秒                                                   | 需要总线带宽、进程占用、健康状态       | low + DF/Hylink/XHCL 带宽、`hcu_health_status`、进程类 `hcu_process_*`                                   |
| `high`   | 在 medium 基础上增加 4 类约 1 秒查询；整轮共用 4 个 worker 重叠等待，不再按卡串行叠加 | 需要 PCIe 吞吐、采样窗口利用率         | medium + 下表「高成本」指标                                                                              |

#### 高成本指标（仅 `high`）

| 内部指标名                                                   | dcgm API                                    | hy-smi 参考     |                          文档中位耗时 | 说明                                       |
|--------------------------------------------------------------|---------------------------------------------|-----------------|--------------------------------------:|--------------------------------------------|
| `hcu_pciebw_mb` / `hcu_pcie_sent_mb` / `hcu_pcie_receive_mb` | `PcieBw`                                    | `--showbw`      |                              ~1088 ms | 固定约 1s 吞吐窗口；三指标合并一次调用     |
| `hcu_util_percent`                                           | `DevBusyPercent`                            | `--showhcuutil` |                              ~1025 ms | last second busy%                          |
| `hcu_cu_usage`                                               | `HCUCuUsage`                                | `--showcuutil`  |                              ~1074 ms | last second CU 利用率                      |
| `hcu_sampled_usage`                                          | `HCUSampledUsage`                           | 无独立 CLI      | ≈ `--sample-duration-ms`（默认 1000） | 调用方指定采样窗口                         |
| `hcu_cu_sampled_usage` / `hcu_cu_util`                       | `HCUCUSampledUsage`（一次调用填两个指标）   | 无独立 CLI      |              ≈ `--sample-duration-ms` | `hcu_cu_util` 不再单独调用 `DevCuUtil`     |
| `hcu_wave_sampled_usage` / `hcu_wave_util`                   | `HCUWaveSampledUsage`（一次调用填两个指标） | 无独立 CLI      |              ≈ `--sample-duration-ms` | `hcu_wave_util` 不再单独调用 `DevWaveUtil` |

> `PcieBw` 与三项采样查询在普通指标和虚拟卡指标之后执行，所有卡共用 4 个 worker。同一接口只调用一次。`hcu_util_percent` 和 `hcu_cu_usage` 仍走原来的串行路径。可将 `--sample-duration-ms` 调小以降低采样类耗时，并重新压测。

#### 中成本补充（`medium` / `high`）

| 内部指标名                     | dcgm API                                | hy-smi 参考       |                   文档中位耗时 |
|--------------------------------|-----------------------------------------|-------------------|-------------------------------:|
| `hcu_df_bw_*`                  | `DFBandwidth`                           | `--showdfbw`      |                         ~54 ms |
| `hcu_hylink_*` / `hcu_xhcl_bw` | `HyLinkStatusByHcuId` / `XHCLBandwidth` | `--showxhclbw` 等 | 数毫秒～采样 delay（环境相关） |
| `hcu_health_status`            | `HCUHealthCheck`                        | `--healthcheck`   |                         ~44 ms |
| `hcu_process_*`                | `ProcessHCUInfo` 等                     | `--showpids`      |         ~36 ms（进程多时上升） |

#### 低成本示例（`low` 及更高档均包含）

温度、功耗、`hcu_utilizationrate`（`HCUUse`，约 13 ms）、显存、时钟、ECC、风扇、PCIe 宽度/时钟/重放计数、NUMA、vHCU 等。`hcu_util_percent` 属于 high 档的约 1s 窗口指标。完整列表见源码 `pkg/util/util.go` 中 `metricsLevelLow`。

#### 与 `--enable-metrics` 的关系

| 配置                  | 行为                                                |
|-----------------------|-----------------------------------------------------|
| 仅 `--metrics-level`  | 按档位启用预设指标集                                |
| 仅 `--enable-metrics` | 精确启用列出的内部指标名                            |
| 两者同时配置          | **`--enable-metrics` 覆盖档位**。若同时指定了非 `high` 的 `--metrics-level`，启动日志会提示忽略该档位 |

```bash
# 档位方式
./hcu-exporter --metrics-level=medium

# 精确列表（即使写了 metrics-level=low 也会被覆盖）
./hcu-exporter --metrics-level=low --enable-metrics=hcu_temp,hcu_pciebw_mb
```

### 1.3.2 指标与标签自定义

Exporter 对外暴露的指标名、以及名称里带产品族前缀的 Label，默认跟随 `RESOURCE_PREFIX`。`RESOURCE_PREFIX=hcu` 时导出名与内部名相同。改为 `*cu` 时：

| 改写后的名称（`METRICS_DEFINE` / `LABEL_DEFINE` 的 key） | 对应内部名                                     |
|----------------------------------------------------------|------------------------------------------------|
| `*cu_ce_count`                                           | `hcu_ce_count`                                 |
| `v*cu_utilizationrate`                                   | `vhcu_utilizationrate`                         |
| `*cu_process_hcu_percent`                                | `hcu_process_hcu_percent`（只改开头的 `hcu_`） |
| Label `*cu_pod_name`                                     | `hcu_pod_name`                                 |
| Label `v*cu_minor_number`                                | `vhcu_minor_number`                            |

规则：`hcu_*` 改为 `<family>_*`，`vhcu_*` 改为 `v<family>_*`。`*cu` 中的 `*` 表示任意字符。K8s 资源名仍使用 `hygon.com/*cu` 这一产品族写法。

`METRICS_DEFINE` 和 `LABEL_DEFINE` 的 **key 写改写之后的名称**。前缀是 `*cu` 时，把 `*cu_ce_count` 再导出为 `ce_count` 应写 `{"*cu_ce_count":"ce_count"}`，不要写内部名 `hcu_ce_count`。未列出的名称仍按 `RESOURCE_PREFIX` 改写。`--enable-metrics` 仍使用内部名（`hcu_temp`），它只决定采集哪些指标。

仓库里的 Grafana 面板查询的是默认 `hcu_*` 名称。换前缀后需要改查询，或用 `METRICS_DEFINE` / `LABEL_DEFINE` 把需要保留的名字钉回去。

#### `--metrics-define`：重命名指标

JSON 格式为 `{"改写后的指标名": "展示名"}`：

- **Key** 是 `RESOURCE_PREFIX` 改写后的指标名。前缀为 `hcu` 时写 `hcu_ce_count`；前缀为 `*cu` 时写 `*cu_ce_count`
- **Value** 为 `/metrics` 中实际暴露的 Prometheus 指标名
- 未出现在 JSON 中的指标按 `RESOURCE_PREFIX` 改写前缀；前缀为 `hcu` 时保持原名
- 所有最终展示名（含自动改写后的名字）必须全局唯一；配置非法时启动失败

`RESOURCE_PREFIX=*cu` 时：

```json
{
  "*cu_ce_count": "ce_count",
  "*cu_compute_unit_count": "compute_unit_count"
}
```

上例中，`*cu_ce_count` 导出为 `ce_count`，`*cu_compute_unit_count` 导出为 `compute_unit_count`，其余指标仍按 `*cu_*` / `v*cu_*` 导出。前缀为 `hcu` 时，key 与原来一样，写 `hcu_ce_count`。

#### `--label-define`：重命名 Label

JSON 格式为 `{"改写后的 label 名": "展示 label 名"}`，**全局生效**：

- **Key** 是 `RESOURCE_PREFIX` 改写后的 Label 名。不带产品族前缀的 Label（如 `block_type`、`device_id`）名称不变
- 对所有指标，只要包含该 Label，导出时统一替换为展示名
- 未出现在配置中、且以 `hcu_` / `vhcu_` 开头的 Label 按 `RESOURCE_PREFIX` 改写
- 展示 Label 名必须全局唯一；若某指标在重命名后出现 Label 重名，启动失败

`RESOURCE_PREFIX=*cu` 时：

```json
{
  "block_type": "b_type",
  "*cu_pod_name": "pod_name",
  "*cu_pod_namespace": "namespace",
  "device_id": "uuid"
}
```

上例中，`device_id` 导出为 `uuid`，`*cu_pod_name` 导出为 `pod_name`，`block_type` 导出为 `b_type`。前缀为 `hcu` 时，pod 相关 key 仍写 `hcu_pod_name`、`hcu_pod_namespace`。

#### 配置关系说明

| 配置项              | 使用的指标名称体系             | 说明                                                          |
|---------------------|--------------------------------|---------------------------------------------------------------|
| `--metrics-level`   | 内部指标名预设集               | 按采集成本启用 low / medium / high 档指标                     |
| `--enable-metrics`  | 内部指标名                     | 精确控制采集与注册哪些指标（覆盖档位）                        |
| `--resource-prefix` | 内部名中的 `hcu` / `vhcu` 前缀 | 未被下面两项点名的指标名和 Label 按此前缀导出                 |
| `--metrics-define`  | 改写后的指标名 → 展示名        | 控制 `/metrics` 中的指标名，优先于 `--resource-prefix`        |
| `--label-define`    | 改写后的 Label 名 → 展示名     | 全局控制 `/metrics` 中的 Label 名，优先于 `--resource-prefix` |

采集逻辑始终基于内部指标名运行；仅在对外暴露时应用展示名与 Label 重命名。


## 1.4 集成监控

若k8s集群已经部署Prometheus，HCU-Exporter采集的指标将自动抓取到Prometheus中，用户可以通过Prometheus查询验证指标的采集情况。如下为HCU温度指标hcu_temp通过Prometheus的采集存储详情：

![](prometheus_hcu_temp.png)



为方便用户进行HCU指标的可视化查看与展示，用户可通过开发者社区进行Grafana Dashboard的获取，一个示例的Dashboard展示如下。

![](grafana_dashboard.png)



