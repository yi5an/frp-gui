<template>
  <el-container class="service-container">
    <Layout>
      <el-row :gutter="20" class="service-content">
        <!-- 服务状态 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>服务状态</span>
            </template>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="服务名称">
                {{ serviceStatus?.name || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="加载状态">
                <el-tag :type="getLoadStateType(serviceStatus?.loadState)">
                  {{ serviceStatus?.loadState || '-' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="活动状态">
                <el-tag :type="getActiveStateType(serviceStatus?.activeState)">
                  {{ serviceStatus?.activeState || '-' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="子状态">
                {{ serviceStatus?.subState || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="描述">
                {{ serviceStatus?.description || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="开机自启">
                <el-tag :type="serviceStatus?.enabled ? 'success' : 'info'">
                  {{ serviceStatus?.enabled ? '已启用' : '未启用' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="主进程 PID">
                {{ serviceStatus?.mainPID || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="内存使用">
                {{ formatMemory(serviceStatus?.memoryCurrent) }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-col>

        <!-- 服务控制 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>服务控制</span>
            </template>
            <el-space wrap>
              <el-button
                type="primary"
                :icon="VideoPlay"
                :loading="loading"
                :disabled="isServiceRunning"
                @click="handleStart"
              >
                启动服务
              </el-button>
              <el-button
                type="warning"
                :icon="VideoPause"
                :loading="loading"
                :disabled="!isServiceRunning"
                @click="handleStop"
              >
                停止服务
              </el-button>
              <el-button
                type="info"
                :icon="Refresh"
                :loading="loading"
                @click="handleRestart"
              >
                重启服务
              </el-button>
              <el-button
                :type="serviceStatus?.enabled ? 'warning' : 'success'"
                :icon="serviceStatus?.enabled ? Unlock : Lock"
                :loading="loading"
                @click="handleToggleEnable"
              >
                {{ serviceStatus?.enabled ? '禁用开机自启' : '启用开机自启' }}
              </el-button>
            </el-space>
          </el-card>
        </el-col>

        <!-- 服务日志 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span>服务日志</span>
                <el-button :icon="Refresh" @click="fetchLogs" :loading="loading">
                  刷新
                </el-button>
              </div>
            </template>
            <div class="log-container">
              <pre class="log-content">{{ logs || '暂无日志' }}</pre>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  VideoPlay,
  VideoPause,
  Refresh,
  Lock,
  Unlock
} from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import { useFrpStore } from '@/stores/frp'
import { storeToRefs } from 'pinia'

const frpStore = useFrpStore()

// 使用 storeToRefs 保持响应性
const { serviceStatus, logs, loading, isServiceRunning } = storeToRefs(frpStore)

let logInterval: number | null = null

onMounted(async () => {
  try {
    await frpStore.fetchServiceStatus()
    await fetchLogs()
    // 每5秒自动刷新日志
    logInterval = window.setInterval(() => {
      fetchLogs()
    }, 5000)
  } catch (error) {
    ElMessage.error('加载服务状态失败')
  }
})

onUnmounted(() => {
  if (logInterval !== null) {
    clearInterval(logInterval)
  }
})

async function fetchLogs() {
  try {
    await frpStore.fetchLogs()
  } catch (error) {
    ElMessage.error('加载日志失败')
  }
}

async function handleStart() {
  try {
    await frpStore.startService('frpc')
    ElMessage.success('服务启动成功')
  } catch (error) {
    ElMessage.error('服务启动失败')
  }
}

async function handleStop() {
  try {
    await frpStore.stopService('frpc')
    ElMessage.success('服务停止成功')
  } catch (error) {
    ElMessage.error('服务停止失败')
  }
}

async function handleRestart() {
  try {
    await frpStore.restartService('frpc')
    ElMessage.success('服务重启成功')
  } catch (error) {
    ElMessage.error('服务重启失败')
  }
}

async function handleToggleEnable() {
  try {
    const status = frpStore.serviceStatus
    if (status?.enabled) {
      await frpStore.disableService('frpc')
      ElMessage.success('已禁用开机自启')
    } else {
      await frpStore.enableService('frpc')
      ElMessage.success('已启用开机自启')
    }
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

function getLoadStateType(state?: string) {
  if (state === 'loaded') return 'success'
  if (state === 'not-found') return 'danger'
  return 'info'
}

function getActiveStateType(state?: string) {
  if (state === 'active') return 'success'
  if (state === 'inactive') return 'info'
  if (state === 'failed') return 'danger'
  return 'warning'
}

function formatMemory(bytes?: number) {
  if (!bytes) return '-'
  const mb = bytes / 1024 / 1024
  return `${mb.toFixed(2)} MB`
}
</script>

<style scoped>
.service-container {
  height: 100%;
}

.service-content {
  padding: 20px;
}

.log-container {
  background-color: #1e1e1e;
  border-radius: 4px;
  padding: 16px;
  max-height: 400px;
  overflow-y: auto;
}

.log-content {
  margin: 0;
  color: #d4d4d4;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
