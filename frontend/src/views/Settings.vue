<template>
  <el-container class="settings-container">
    <Layout>
      <el-row :gutter="20" class="settings-content">
        <!-- FRP 版本管理 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>FRP 版本管理</span>
            </template>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="当前版本">
                <el-tag type="success">{{ currentVersion || '未安装' }}</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="安装状态">
                <el-tag :type="installed ? 'success' : 'danger'">
                  {{ installed ? '已安装' : '未安装' }}
                </el-tag>
              </el-descriptions-item>
            </el-descriptions>
            <el-divider />
            <el-space wrap>
              <el-select
                v-model="selectedVersion"
                placeholder="选择要安装的版本"
                style="width: 300px"
                :loading="loadingVersions"
              >
                <el-option
                  v-for="version in availableVersions"
                  :key="version"
                  :label="version"
                  :value="version"
                />
              </el-select>
              <el-button
                type="primary"
                :icon="Download"
                :loading="installing"
                @click="handleInstall"
              >
                安装 FRP
              </el-button>
              <el-button :icon="Refresh" @click="fetchVersions" :loading="loadingVersions">
                刷新版本列表
              </el-button>
            </el-space>
          </el-card>
        </el-col>

        <!-- 应用设置 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>应用设置</span>
            </template>
            <el-form label-width="150px" style="max-width: 600px">
              <el-form-item label="Web 服务器端口">
                <el-input-number :min="1024" :max="65535" v-model="settings.port" />
                <span style="margin-left: 10px; color: #909399;">
                  修改后需要重启应用
                </span>
              </el-form-item>
              <el-form-item label="日志保留天数">
                <el-input-number :min="1" :max="365" v-model="settings.logRetentionDays" />
                <span style="margin-left: 10px; color: #909399;">
                  天
                </span>
              </el-form-item>
              <el-form-item label="自动清理日志">
                <el-switch v-model="settings.autoCleanLogs" />
                <span style="margin-left: 10px; color: #909399;">
                  自动删除超过保留天数的日志
                </span>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="handleSaveSettings" :loading="loading">
                  保存设置
                </el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </el-col>

        <!-- 系统信息 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>系统信息</span>
            </template>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="应用版本">
                {{ appVersion }}
              </el-descriptions-item>
              <el-descriptions-item label="构建时间">
                {{ buildTime }}
              </el-descriptions-item>
              <el-descriptions-item label="Go 版本">
                {{ goVersion }}
              </el-descriptions-item>
              <el-descriptions-item label="操作系统">
                {{ os }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-col>

        <!-- 关于 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>关于</span>
            </template>
            <p>
              <strong>FRP GUI</strong> 是一个基于 Web 的 FRP 内网穿透管理工具,
              提供可视化的配置界面和服务管理功能。
            </p>
            <p>项目地址: <el-link href="https://github.com/yi5an/frp-gui" target="_blank">
              https://github.com/yi5an/frp-gui
            </el-link></p>
            <p>许可协议: MIT License</p>
          </el-card>
        </el-col>
      </el-row>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, Refresh } from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import api from '@/api'

// FRP 版本相关
const currentVersion = ref('v0.52.3')
const installed = ref(true)
const availableVersions = ref([])
const selectedVersion = ref('')
const loadingVersions = ref(false)
const installing = ref(false)

// 应用设置
const settings = ref({
  port: 8080,
  logRetentionDays: 30,
  autoCleanLogs: true
})
const loading = ref(false)

// 系统信息
const appVersion = ref('v1.0.0')
const buildTime = ref('2025-02-05')
const goVersion = ref('go1.22.2')
const os = ref('Linux')

onMounted(async () => {
  console.log('[Settings] onMounted 开始')
  try {
    await fetchVersions()
    await fetchSystemInfo()
    console.log('[Settings] 数据加载完成')
  } catch (error) {
    console.error('[Settings] 加载失败:', error)
  }
})

async function fetchVersions() {
  try {
    console.log('[Settings] 开始获取版本列表...')
    loadingVersions.value = true
    const data = await api.frp.getVersions()
    console.log('[Settings] 版本列表:', data)
    availableVersions.value = data.versions || []
    if (availableVersions.value.length > 0 && !selectedVersion.value) {
      selectedVersion.value = availableVersions.value[0]
    }
  } catch (error) {
    console.error('[Settings] 获取版本列表失败:', error)
    ElMessage.error('获取版本列表失败')
  } finally {
    loadingVersions.value = false
  }
}

async function handleInstall() {
  if (!selectedVersion.value) {
    ElMessage.warning('请先选择要安装的版本')
    return
  }

  try {
    await ElMessageBox.confirm(`确定要安装 FRP ${selectedVersion.value} 吗?`, '提示', {
      type: 'warning'
    })
    installing.value = true
    await api.frp.install({ version: selectedVersion.value })
    ElMessage.success('安装成功')
    currentVersion.value = selectedVersion.value
    installed.value = true
  } catch (error) {
    ElMessage.error('安装失败')
  } finally {
    installing.value = false
  }
}

async function handleSaveSettings() {
  try {
    loading.value = true
    // TODO: 实现保存设置
    await new Promise(resolve => setTimeout(resolve, 1000))
    ElMessage.success('设置保存成功')
  } catch (error) {
    ElMessage.error('设置保存失败')
  } finally {
    loading.value = false
  }
}

async function fetchSystemInfo() {
  try {
    console.log('[Settings] 开始获取系统信息...')
    const data = await api.version()
    console.log('[Settings] 系统信息:', data)
    appVersion.value = data.version
    buildTime.value = data.build_time
  } catch (error) {
    console.error('[Settings] 获取系统信息失败:', error)
    ElMessage.error('获取系统信息失败')
  }
}
</script>

<style scoped>
.settings-container {
  height: 100%;
}

.settings-content {
  padding: 20px;
}

p {
  margin: 8px 0;
  color: #606266;
}
</style>
