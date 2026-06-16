<template>
    <el-space>

        <div>
            <linux class="target_icon" />
        </div>

        <el-descriptions class="margin-top" :column="3" border>
            <template #title>
                <div class="target-title">
                    {{ currTarget.targetName }}
                </div>
                <div class="target-subtitle">
                    {{ currTarget.targetId }}
                </div>
            </template>
            <template #extra>
                <el-button type="primary" size="small">查看详情</el-button>
            </template>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        主机名
                    </div>
                </template>
                kooriookami
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        操作系统
                    </div>
                </template>
                kooriookami
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        内核版本
                    </div>
                </template>
                kooriookami
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        CPU
                    </div>
                </template>
                64-Core Intel(R) Xeon(R) Platinum 8260 CPU @ 2.40GHz
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        内存容量
                    </div>
                </template>
                128 GB
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        存储容量
                    </div>
                </template>
                128 TB
            </el-descriptions-item>
             <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        网卡
                    </div>
                </template>
                eth0, eth1, eth2
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        IP 地址
                    </div>
                </template>
                10.11.12.13、10.11.12.14、10.11.12.15
            </el-descriptions-item>
            <el-descriptions-item>
                <template #label>
                    <div class="cell-item">
                        MAC 地址
                    </div>
                </template>
                00:1A:2B:3C:4D:5E, 00:1A:2B:3C:4D:5F, 00:1A:2B:3C:4D:60
            </el-descriptions-item>
        </el-descriptions>

    </el-space>
    <!-- <el-space size="default" :spacer="spacer" wrap>
        <el-statistic title="CPU核心" :value="268500" />
        <el-statistic title="内存使用" :value="268500" />
        <el-statistic title="磁盘使用" :value="268500" />
        <el-statistic title="网络流量" :value="268500">
            <template #suffix>/100</template>
        </el-statistic>
    </el-space> -->
</template>
<script lang="js" setup>
import { h, reactive } from 'vue'
import { ElDivider } from 'element-plus'
import Linux from './icon/linux.vue'
import { Target } from '@/scripts/target.js'

const spacer = h(ElDivider, { direction: 'vertical' })
const currTarget = reactive(new Target("testId", "Test Target"))
</script>
<style lang="scss" scoped>
.target_icon {
    background-color: #f5f5f5;
    width: 200px;
    height: 200px;
}
.target-title {
    font-size: 24px;
    font-weight: bold;
}
.target-subtitle {
    font-size: 18px;
    color: #888;
}
</style>