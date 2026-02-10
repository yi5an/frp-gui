<template>
  <el-container class="download-container">
    <Layout>
      <div class="download-page">
        <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><Download /></el-icon>
          <span>FRP 安装管理</span>
        </div>
      </template>

      <div class="version-info">
        <el-row :gutter="20">
          <el-col :span="12">
            <div class="version-card">
              <h3>FRPC 状态</h3>
              <div class="version-status" v-if="frpStatus.frpc">
                <el-tag type="success" effect="plain">已安装 v{{ frpStatus.frpc.version }}</el-tag>
              </div>
              <div class="version-status" v-else>
                <el-tag type="info" effect="plain">未安装</el-tag>
              </div>
            </div>
          </el-col>
          <el-col :span="12">
            <div class="version-card">
              <h3>FRPS 状态</h3>
              <div class="version-status" v-if="frpStatus.frps">
                <el-tag type="success" effect="plain">已安装 v{{ frpStatus.frps.version }}</el-tag>
              </div>
              <div class="version-status" v-else>
                <el-tag type="info" effect="plain">未安装</el-tag>
              </div>
            </div>
          </el-col>
        </el-row>
      </div>
    </el-card>

    <el-card shadow="never" style="margin-top: 20px">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><Files /></el-icon>
          <span>可用版本</span>
        </div>
      </template>

      <div v-loading="loading">
        <el-empty v-if="versions.length === 0" description="暂无可用版本" />

        <el-table :data="versions" style="width: 100%" v-else>
          <el-table-column prop="tag_name" label="版本号" width="180">
            <template #default="scope">
              <el-tag size="small">{{ scope.row }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作">
            <template #default="scope">
              <el-button
                type="primary"
                size="small"
                @click="installVersion(scope.row, 'frpc')"
                :loading="installing"
              >
                <el-icon><Download /></el-icon>
                安装 FRPC
              </el-button>
              <el-button
                type="success"
                size="small"
                @click="installVersion(scope.row, 'frps')"
                :loading="installing"
              >
                <el-icon><Download /></el-icon>
                安装 FRPS
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
      </div>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Download, Files } from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import api from '@/api'

const versions = ref([])
const frpStatus = ref<any>({
  frpc: null,
  frps: null
})
const loading = ref(false)
const installing = ref(false)

const fetchVersions = async () => {
  loading.value = true
  try {
    const response = await api.frp.getVersions()
    versions.value = response.versions || []
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '获取版本列表失败')
  } finally {
    loading.value = false
  }
}

const fetchStatus = async () => {
  try {
    const response = await api.frp.getStatus()
    frpStatus.value = response
  } catch (error) {
    console.error('获取状态失败:', error)
  }
}

const installVersion = async (version, frpType) => {
  installing.value = true
  try {
    await api.frp.install({ version, frp_type: frpType })
    ElMessage.success(`${frpType.toUpperCase()} 安装成功`)
    await fetchStatus()
  } catch (error) {
    ElMessage.error(error.response?.data?.error || `安装 ${frpType.toUpperCase()} 失败`)
  } finally {
    installing.value = false
  }
}

onMounted(() => {
  fetchVersions()
  fetchStatus()
})
</script>

<style scoped>
.download-container {
  height: 100%;
}

.download-page {
  padding: 0;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: var(--primary-color);
}

.version-info {
  padding: 10px 0;
}

.version-card {
  padding: 20px;
  background: var(--bg-color);
  border-radius: 8px;
  text-align: center;
}

.version-card h3 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: var(--text-color);
}

.version-status {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
}

:deep(.el-table) {
  font-size: 14px;
}

:deep(.el-table__header-wrapper) {
  background: var(--bg-color);
}
</style>
