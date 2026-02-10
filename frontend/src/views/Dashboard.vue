<template>
  <el-container class="dashboard-container">
    <Layout>
      <div class="dashboard-page">
        <!-- 顶部大卡片 - 服务状态 -->
        <div class="status-card-container">
          <div class="status-card">
            <!-- 左侧: 圆形状态指示器 -->
            <div class="status-indicator">
              <div class="indicator-circle">
                <!-- 旋转动画 -->
                <div v-if="isServiceRunning" class="circle-animation circle-1"></div>
                <div v-if="isServiceRunning" class="circle-animation circle-2"></div>
                <div v-if="isServiceRunning" class="circle-animation circle-3"></div>

                <!-- 中心图标 -->
                <div class="indicator-center">
                  <el-icon :size="64" :color="isServiceRunning ? '#7EC050' : '#E47470'">
                    <component :is="isServiceRunning ? 'CircleCheck' : 'CircleClose'" />
                  </el-icon>
                </div>
              </div>
            </div>

            <!-- 右侧: 状态信息 -->
            <div class="status-info">
              <div class="status-title">
                <el-icon :size="24" :color="isServiceRunning ? '#7EC050' : '#E47470'">
                  <component :is="isServiceRunning ? 'CircleCheck' : 'CircleClose'" />
                </el-icon>
                <span class="status-text">
                  {{ isServiceRunning ? 'FRPC 运行中' : 'FRPC 已停止' }}
                </span>
              </div>

              <div v-if="isServiceRunning && serviceStatus" class="status-details">
                <div class="detail-item">
                  <span class="detail-label">运行时间:</span>
                  <span class="detail-value">{{ formatUptime }}</span>
                </div>
                <div class="detail-item">
                  <span class="detail-label">进程 ID:</span>
                  <span class="detail-value">{{ serviceStatus.mainPID || '-' }}</span>
                </div>
                <div class="detail-item">
                  <span class="detail-label">内存使用:</span>
                  <span class="detail-value">{{ formatMemory(serviceStatus.memoryCurrent) }}</span>
                </div>
              </div>

              <div class="status-actions">
                <el-button
                  v-if="!isServiceRunning"
                  type="primary"
                  size="large"
                  :icon="VideoPlay"
                  @click="handleStart"
                  :loading="loading"
                >
                  启动服务
                </el-button>
                <el-button
                  v-else
                  type="danger"
                  size="large"
                  :icon="VideoPause"
                  @click="handleStop"
                  :loading="loading"
                >
                  停止服务
                </el-button>
                <el-button
                  size="large"
                  :icon="Refresh"
                  @click="handleRestart"
                  :loading="loading"
                >
                  重启
                </el-button>
                <el-button
                  size="large"
                  @click="$router.push('/service')"
                >
                  查看日志
                </el-button>
              </div>
            </div>
          </div>
            </div>

        <!-- 配置卡片 -->
        <el-row :gutter="20" class="config-cards">
          <el-col :xs="24" :sm="12" :md="8">
            <div class="info-card server-card">
              <div class="card-icon">
                <el-icon :size="32" color="#5A3DAA"><Connection /></el-icon>
              </div>
              <div class="card-content">
                <div class="card-title">服务器地址</div>
                <div class="card-value">{{ config.serverAddr }}</div>
                <div class="card-subtitle">端口: {{ config.serverPort }}</div>
              </div>
            </div>
          </el-col>

          <el-col :xs="24" :sm="12" :md="8">
            <div class="info-card proxy-card">
              <div class="card-icon">
                <el-icon :size="32" color="#7EC050"><List /></el-icon>
              </div>
              <div class="card-content">
                <div class="card-title">代理数量</div>
                <div class="card-value">{{ proxyCount }}</div>
                <div class="card-subtitle">个规则</div>
              </div>
            </div>
          </el-col>

          <el-col :xs="24" :sm="12" :md="8">
            <div class="info-card auth-card">
              <div class="card-icon">
                <el-icon :size="32" color="#5ec7fe"><Lock /></el-icon>
              </div>
              <div class="card-content">
                <div class="card-title">认证方式</div>
                <div class="card-value">{{ config.auth?.method || '无' }}</div>
                <div class="card-subtitle">{{ config.transport?.protocol || 'tcp' }}</div>
              </div>
            </div>
          </el-col>
            </el-row>

        <!-- 代理列表 -->
        <div class="proxy-section">
          <div class="section-header">
            <h3>代理列表</h3>
            <el-button type="primary" :icon="Plus" @click="$router.push('/config')">
              添加代理
            </el-button>
          </div>

          <el-empty v-if="proxies.length === 0" description="暂无代理配置" />

          <el-row v-else :gutter="15">
            <el-col
              v-for="proxy in proxies"
              :key="proxy.name"
              :xs="24"
              :sm="12"
              :md="8"
              :lg="6"
              class="proxy-col"
            >
              <div class="proxy-card" :class="`proxy-type-${proxy.type}`">
                <div class="proxy-header">
                  <el-tag size="small" :type="getProxyTypeTag(proxy.type)">
                    {{ proxy.type.toUpperCase() }}
                  </el-tag>
                  <el-dropdown>
                    <el-button type="text" :icon="MoreFilled" />
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item @click="handleEdit(proxy)">
                          <el-icon><Edit /></el-icon>
                          编辑
                        </el-dropdown-item>
                        <el-dropdown-item @click="handleDelete(proxy)">
                          <el-icon><Delete /></el-icon>
                          删除
                        </el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>

                <div class="proxy-name">{{ proxy.name }}</div>

                <div class="proxy-info">
                  <div class="info-item">
                    <span class="label">本地:</span>
                    <span class="value">{{ proxy.localIP || '0.0.0.0' }}:{{ proxy.localPort }}</span>
                  </div>

                  <div class="info-item" v-if="proxy.type === 'tcp' || proxy.type === 'udp'">
                    <span class="label">远程:</span>
                    <span class="value">:{{ proxy.remotePort }}</span>
                  </div>

                  <div class="info-item" v-if="proxy.type === 'http' || proxy.type === 'https'">
                    <span class="label">域名:</span>
                    <span class="value">{{ proxy.customDomains?.[0] || proxy.subdomain || '-' }}</span>
                  </div>
                </div>
              </div>
            </el-col>
          </el-row>
        </div>
      </div>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  VideoPlay,
  VideoPause,
  Refresh,
  Plus,
  Connection,
  List,
  Lock,
  CircleCheck,
  CircleClose,
  MoreFilled,
  Edit,
  Delete
} from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import { useFrpStore } from '@/stores/frp'
import { storeToRefs } from 'pinia'

const router = useRouter()
const frpStore = useFrpStore()

// 使用 storeToRefs 保持响应性
const { config, proxies, serviceStatus, loading, isServiceRunning, proxyCount } = storeToRefs(frpStore)

const startTime = ref(null)

// 计算运行时间
const formatUptime = computed(() => {
  if (!startTime.value) return '-'

  const now = new Date()
  const diff = now.getTime() - startTime.value.getTime()
  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}天 ${hours % 24}小时`
  if (hours > 0) return `${hours}小时 ${minutes % 60}分钟`
  if (minutes > 0) return `${minutes}分钟 ${seconds % 60}秒`
  return `${seconds}秒`
})

onMounted(async () => {
  try {
    console.log('[Dashboard] 开始加载数据...')
    await Promise.all([
      frpStore.fetchConfig(),
      frpStore.fetchProxies(),
      frpStore.fetchServiceStatus()
    ])
    console.log('[Dashboard] 数据加载完成')
    console.log('[Dashboard] config.value:', config.value)
    console.log('[Dashboard] proxies.value:', proxies.value)
    console.log('[Dashboard] serviceStatus.value:', serviceStatus.value)
    console.log('[Dashboard] isServiceRunning.value:', isServiceRunning.value)

    if (isServiceRunning.value) {
      startTime.value = new Date()
    }
  } catch (error) {
    console.error('[Dashboard] 加载数据失败:', error)
    ElMessage.error('加载数据失败')
  }
})

async function handleStart() {
  try {
    await frpStore.startService('frpc')
    startTime.value = new Date()
    ElMessage.success('服务启动成功')
  } catch (error) {
    ElMessage.error('服务启动失败')
  }
}

async function handleStop() {
  try {
    await frpStore.stopService('frpc')
    startTime.value = null
    ElMessage.success('服务停止成功')
  } catch (error) {
    ElMessage.error('服务停止失败')
  }
}

async function handleRestart() {
  try {
    await frpStore.restartService('frpc')
    startTime.value = new Date()
    ElMessage.success('服务重启成功')
  } catch (error) {
    ElMessage.error('服务重启失败')
  }
}

function handleEdit(proxy) {
  router.push({ name: 'Config', query: { edit: proxy.name } })
}

async function handleDelete(proxy) {
  try {
    await ElMessageBox.confirm(`确定要删除代理 "${proxy.name}" 吗?`, '提示', {
      type: 'warning'
    })
    await frpStore.deleteProxy(proxy.name)
    ElMessage.success('删除成功')
  } catch {
    // 用户取消
  }
}

function formatMemory(bytes) {
  if (!bytes) return '-'
  const mb = bytes / 1024 / 1024
  return `${mb.toFixed(2)} MB`
}

function getProxyTypeTag(type) {
  const tags = {
    tcp: 'success',
    udp: 'info',
    http: 'warning',
    https: 'danger'
  }
  return tags[type] || ''
}
</script>

<style scoped>
.dashboard-container {
  height: 100%;
}

.dashboard-page {
  width: 100%;
  height: 100%;
}

/* 顶部状态卡片 */
.status-card-container {
  margin-bottom: 24px;
}

.status-card {
  background: #fff;
  border-radius: 16px;
  padding: 32px;
  display: flex;
  align-items: center;
  gap: 40px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.04);
}

.status-indicator {
  flex-shrink: 0;
}

.indicator-circle {
  width: 140px;
  height: 140px;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 旋转动画 */
@keyframes rotate {
  0% {
    transform: rotate(0deg);
  }
  100% {
    transform: rotate(360deg);
  }
}

.circle-animation {
  position: absolute;
  border-radius: 50%;
  background-color: #5A3DAA;
  opacity: 0.15;
}

.circle-1 {
  width: 100%;
  height: 100%;
  animation: rotate 6s linear infinite;
}

.circle-2 {
  width: 100%;
  height: 100%;
  top: 10px;
  left: 10px;
  right: 10px;
  bottom: 10px;
  animation: rotate 5s linear infinite;
}

.circle-3 {
  width: 100%;
  height: 100%;
  animation: rotate 7s linear infinite;
}

.indicator-center {
  position: absolute;
  width: 80px;
  height: 80px;
  background: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

/* 状态信息 */
.status-info {
  flex: 1;
}

.status-title {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.status-text {
  font-size: 28px;
  font-weight: 700;
  color: #303133;
}

.status-details {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 24px;
}

.detail-item {
  display: flex;
  gap: 8px;
  font-size: 14px;
}

.detail-label {
  color: #909399;
}

.detail-value {
  color: #5A3DAA;
  font-weight: 600;
}

.status-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

/* 配置信息卡片 */
.config-cards {
  margin-bottom: 24px;
}

.info-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  transition: all 0.3s ease;
}

.info-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
  transform: translateY(-2px);
}

.card-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  background-color: rgba(90, 61, 170, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
}

.card-content {
  flex: 1;
}

.card-title {
  font-size: 14px;
  color: #909399;
  margin-bottom: 4px;
}

.card-value {
  font-size: 24px;
  font-weight: 700;
  color: #303133;
  margin-bottom: 4px;
}

.card-subtitle {
  font-size: 13px;
  color: #5A3DAA;
  font-weight: 500;
}

/* 代理列表 */
.proxy-section {
  background: #fff;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0;
}

.proxy-col {
  margin-bottom: 15px;
}

.proxy-card {
  border-radius: 12px;
  padding: 16px;
  border: 4px solid;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  transition: all 0.3s ease;
  cursor: pointer;
}

.proxy-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

/* 代理类型边框颜色 */
.proxy-type-tcp {
  border-color: #7bbc71;
}

.proxy-type-udp {
  border-color: #5ec7fe;
}

.proxy-type-http {
  border-color: #d3585b;
}

.proxy-type-https {
  border-color: #5f3bb0;
}

.proxy-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.proxy-name {
  font-size: 16px;
  font-weight: 700;
  color: #303133;
  margin-bottom: 12px;
}

.proxy-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.info-item {
  font-size: 13px;
  display: flex;
  gap: 4px;
}

.info-item .label {
  color: #909399;
}

.info-item .value {
  color: #5A3DAA;
  font-weight: 600;
}

/* 响应式 */
@media (max-width: 768px) {
  .status-card {
    flex-direction: column;
    gap: 24px;
    padding: 20px;
  }

  .status-text {
    font-size: 22px;
  }

  .indicator-circle {
    width: 120px;
    height: 120px;
  }
}
</style>
