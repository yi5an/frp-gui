<template>
  <el-container class="dashboard-container">
    <Layout>
      <el-row :gutter="20" class="dashboard-content">
        <!-- 服务状态卡片 -->
        <el-col :xs="24" :sm="12" :md="6">
          <el-card shadow="hover" class="status-card">
            <div class="card-header">
              <el-icon :size="24" :color="isServiceRunning ? '#67C23A' : '#F56C6C'">
                <CircleCheck v-if="isServiceRunning" />
                <CircleClose v-else />
              </el-icon>
              <span>服务状态</span>
            </div>
            <div class="card-value">
              {{ isServiceRunning ? '运行中' : '已停止' }}
            </div>
            <div class="card-desc">
              {{ serviceStatus?.subState || '-' }}
            </div>
          </el-card>
        </el-col>

        <!-- 代理数量卡片 -->
        <el-col :xs="24" :sm="12" :md="6">
          <el-card shadow="hover" class="status-card">
            <div class="card-header">
              <el-icon :size="24" color="#409EFF">
                <List />
              </el-icon>
              <span>代理数量</span>
            </div>
            <div class="card-value">
              {{ proxyCount }}
            </div>
            <div class="card-desc">
              个代理规则
            </div>
          </el-card>
        </el-col>

        <!-- 快速操作 -->
        <el-col :xs="24" :sm="24" :md="12">
          <el-card shadow="hover" class="action-card">
            <template #header>
              <span>快速操作</span>
            </template>
            <el-space wrap>
              <el-button
                type="primary"
                :icon="VideoPlay"
                :loading="loading"
                @click="handleStart"
              >
                启动服务
              </el-button>
              <el-button
                type="warning"
                :icon="VideoPause"
                :loading="loading"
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
            </el-space>
          </el-card>
        </el-col>

        <!-- 服务器配置 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>服务器配置</span>
            </template>
            <el-descriptions :column="3" border>
              <el-descriptions-item label="服务器地址">
                {{ config.serverAddr }}
              </el-descriptions-item>
              <el-descriptions-item label="服务器端口">
                {{ config.serverPort }}
              </el-descriptions-item>
              <el-descriptions-item label="认证方式">
                {{ config.auth?.method || '-' }}
              </el-descriptions-item>
              <el-descriptions-item label="传输协议">
                {{ config.transport?.protocol || '-' }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-col>

        <!-- 代理列表 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span>代理列表</span>
                <el-button type="primary" :icon="Plus" @click="$router.push('/config')">
                  添加代理
                </el-button>
              </div>
            </template>
            <el-table :data="proxies" style="width: 100%">
              <el-table-column prop="name" label="名称" width="150" />
              <el-table-column prop="type" label="类型" width="100" />
              <el-table-column label="本地地址" width="200">
                <template #default="{ row }">
                  {{ row.localIP || '0.0.0.0' }}:{{ row.localPort }}
                </template>
              </el-table-column>
              <el-table-column label="远程配置">
                <template #default="{ row }">
                  <span v-if="row.type === 'tcp' || row.type === 'udp'">
                    端口: {{ row.remotePort }}
                  </span>
                  <span v-else-if="row.type === 'http' || row.type === 'https'">
                    {{ row.customDomains?.[0] || row.subdomain || '-' }}
                  </span>
                  <span v-else>-</span>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="150">
                <template #default="{ row }">
                  <el-button link type="primary" size="small" @click="handleEdit(row)">
                    编辑
                  </el-button>
                  <el-button link type="danger" size="small" @click="handleDelete(row)">
                    删除
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </el-col>
      </el-row>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  VideoPlay,
  VideoPause,
  Refresh,
  Plus,
  CircleCheck,
  CircleClose,
  List
} from '@element-plus/icons-vue'
import { useFrpStore } from '@/stores/frp'
import Layout from '@/components/Layout.vue'

const router = useRouter()
const frpStore = useFrpStore()

const { config, proxies, serviceStatus, loading, isServiceRunning, proxyCount } = frpStore

onMounted(async () => {
  try {
    await Promise.all([
      frpStore.fetchConfig(),
      frpStore.fetchProxies(),
      frpStore.fetchServiceStatus()
    ])
  } catch (error) {
    ElMessage.error('加载数据失败')
  }
})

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

function handleEdit(proxy: any) {
  router.push({ name: 'Config', query: { edit: proxy.name } })
}

async function handleDelete(proxy: any) {
  try {
    await ElMessageBox.confirm(`确定要删除代理 "${proxy.name}" 吗?`, '提示', {
      type: 'warning'
    })
    await frpStore.deleteProxy(proxy.name)
    ElMessage.success('删除成功')
  } catch (error) {
    // 用户取消
  }
}
</script>

<style scoped>
.dashboard-container {
  height: 100%;
}

.dashboard-content {
  padding: 20px;
}

.status-card,
.action-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  color: #606266;
}

.card-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 8px;
}

.card-desc {
  color: #909399;
  font-size: 14px;
}
</style>
