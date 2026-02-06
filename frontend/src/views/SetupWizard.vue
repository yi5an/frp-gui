<template>
  <div class="setup-wizard">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><MagicStick /></el-icon>
          <span>安装向导</span>
        </div>
      </template>

      <!-- 步骤指示器 -->
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="环境检测" />
        <el-step title="选择版本" />
        <el-step title="安装" />
        <el-step title="完成" />
      </el-steps>

      <!-- 步骤内容 -->
      <div class="step-content">
        <!-- 步骤1: 环境检测 -->
        <div v-show="currentStep === 0" class="step-panel">
          <h3>系统环境检测</h3>
          <p class="step-desc">检查系统是否满足运行 FRP 的要求</p>

          <div v-if="!envChecked" class="env-check-actions">
            <el-button
              type="primary"
              @click="checkEnvironment"
              :loading="checking"
              size="large"
            >
              <el-icon><Odometer /></el-icon>
              开始检测
            </el-button>
          </div>

          <div v-else class="env-results">
            <el-result
              :icon="envCheckSuccess ? 'success' : 'warning'"
              :title="envCheckSuccess ? '环境检测通过' : '环境检测发现警告'"
            >
              <template #sub-title>
                <div v-if="envData.os" class="env-info">
                  <p><strong>操作系统:</strong> {{ envData.os }} {{ envData.os_version }}</p>
                  <p><strong>架构:</strong> {{ envData.arch }} ({{ envData.arch_type }})</p>
                  <p><strong>Systemd:</strong> {{ envData.systemd_running === 'true' ? '运行中' : '未运行' }}</p>
                  <p><strong>Sudo 权限:</strong> {{ envData.has_sudo === 'true' ? '有' : '无' }}</p>
                  <div v-if="envData.frpc_installed === 'true'" class="installed-info">
                    <el-tag type="success">FRPC 已安装: {{ envData.frpc_path || '/usr/local/bin/frpc' }}</el-tag>
                  </div>
                  <div v-if="envData.frps_installed === 'true'" class="installed-info">
                    <el-tag type="success">FRPS 已安装: {{ envData.frps_path || '/usr/local/bin/frps' }}</el-tag>
                  </div>
                </div>
              </template>
              <template #extra>
                <el-button type="primary" @click="nextStep">继续</el-button>
                <el-button @click="checkEnvironment">重新检测</el-button>
              </template>
            </el-result>
          </div>
        </div>

        <!-- 步骤2: 选择版本 -->
        <div v-show="currentStep === 1" class="step-panel">
          <h3>选择安装版本</h3>
          <p class="step-desc">选择要安装的 FRP 版本和类型</p>

          <el-form :model="installForm" label-width="120px" style="max-width: 500px">
            <el-form-item label="FRP 版本">
              <el-select v-model="installForm.version" placeholder="请选择版本" style="width: 100%">
                <el-option
                  v-for="ver in versions"
                  :key="ver"
                  :label="ver"
                  :value="ver"
                />
              </el-select>
            </el-form-item>

            <el-form-item label="安装类型">
              <el-radio-group v-model="installForm.type">
                <el-radio label="frpc">仅客户端 (frpc)</el-radio>
                <el-radio label="frps">仅服务端 (frps)</el-radio>
                <el-radio label="both">全部安装</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="说明">
              <el-alert
                type="info"
                :closable="false"
                show-icon
              >
                <ul>
                  <li><strong>frpc</strong>: FRP 客户端,用于内网穿透</li>
                  <li><strong>frps</strong>: FRP 服务端,部署在服务器上</li>
                  <li><strong>both</strong>: 同时安装客户端和服务端</li>
                </ul>
              </el-alert>
            </el-form-item>
          </el-form>

          <div class="step-actions">
            <el-button @click="prevStep">上一步</el-button>
            <el-button
              type="primary"
              @click="startInstall"
              :disabled="!installForm.version"
            >
              开始安装
            </el-button>
          </div>
        </div>

        <!-- 步骤3: 安装进度 -->
        <div v-show="currentStep === 2" class="step-panel">
          <h3>正在安装</h3>
          <p class="step-desc">
            安装 {{ installForm.type }} {{ installForm.version }}
          </p>

          <div class="install-progress">
            <el-progress
              :percentage="installProgress"
              :status="installStatus"
              :stroke-width="20"
            >
              <span class="percentage">{{ installProgress }}%</span>
            </el-progress>

            <div class="install-log">
              <h4>安装日志</h4>
              <div class="log-content" ref="logContent">
                <div v-for="(log, index) in installLogs" :key="index" class="log-line">
                  <el-tag :type="log.type" size="small">{{ log.time }}</el-tag>
                  <span>{{ log.message }}</span>
                </div>
              </div>
            </div>
          </div>

          <div v-if="installComplete" class="step-actions">
            <el-button type="primary" @click="nextStep">下一步</el-button>
          </div>
        </div>

        <!-- 步骤4: 完成 -->
        <div v-show="currentStep === 3" class="step-panel">
          <el-result
            icon="success"
            title="安装完成!"
            sub-title="FRP 已成功安装到系统中"
          >
            <template #extra>
              <div class="completion-info">
                <el-descriptions :column="1" border>
                  <el-descriptions-item label="版本">
                    {{ installForm.version }}
                  </el-descriptions-item>
                  <el-descriptions-item label="安装类型">
                    {{ installTypeText }}
                  </el-descriptions-item>
                  <el-descriptions-item label="配置目录">
                    <code>/etc/frp</code>
                  </el-descriptions-item>
                  <el-descriptions-item label="二进制目录">
                    <code>/usr/local/bin</code>
                  </el-descriptions-item>
                </el-descriptions>

                <div class="next-steps">
                  <h4>后续步骤</h4>
                  <el-steps direction="vertical" :space="100">
                    <el-step title="编辑配置文件">
                      <template #description>
                        <code>sudo vim /etc/frp/{{ installForm.type === 'frps' ? 'frps' : 'frpc' }}.toml</code>
                      </template>
                    </el-step>
                    <el-step title="启动服务">
                      <template #description>
                        <code>sudo systemctl start frp-{{ installForm.type === 'frps' ? 'frps' : 'frpc' }}</code>
                      </template>
                    </el-step>
                    <el-step title="查看状态">
                      <template #description>
                        <code>sudo systemctl status frp-{{ installForm.type === 'frps' ? 'frps' : 'frpc' }}</code>
                      </template>
                    </el-step>
                  </el-steps>
                </div>

                <div class="final-actions">
                  <el-button type="primary" @click="goToConfig">
                    前往配置页面
                  </el-button>
                  <el-button @click="resetWizard">完成</el-button>
                </div>
              </div>
            </template>
          </el-result>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  MagicStick,
  Odometer
} from '@element-plus/icons-vue'
import api from '@/api'

const router = useRouter()

const currentStep = ref(0)
const checking = ref(false)
const envChecked = ref(false)
const envCheckSuccess = ref(false)
const envData = ref<any>({})

const versions = ref<string[]>([])
const installForm = ref({
  version: '',
  type: 'both' as 'frpc' | 'frps' | 'both'
})

const installProgress = ref(0)
const installStatus = ref<'success' | 'exception' | ''>('')
const installComplete = ref(false)
const installLogs = ref<Array<{ time: string; message: string; type: string }>>([])

const installTypeText = computed(() => {
  const typeMap = {
    frpc: 'FRP 客户端',
    frps: 'FRP 服务端',
    both: 'FRP 客户端 + 服务端'
  }
  return typeMap[installForm.value.type]
})

const checkEnvironment = async () => {
  checking.value = true
  try {
    const response = await api.get('/frp/check-env')
    envChecked.value = true

    if (response.data.success) {
      envCheckSuccess.value = true
      envData.value = response.data.env || {}
      ElMessage.success('环境检测完成')
    } else {
      envCheckSuccess.value = false
      ElMessage.warning('环境检测发现问题,请查看日志')
    }
  } catch (error: any) {
    envChecked.value = true
    envCheckSuccess.value = false
    ElMessage.error(error.response?.data?.error || '环境检测失败')
  } finally {
    checking.value = false
  }
}

const fetchVersions = async () => {
  try {
    const response = await api.getAvailableVersions()
    versions.value = response.data.versions || []
    if (versions.value.length > 0) {
      installForm.value.version = versions.value[0]
    }
  } catch (error: any) {
    ElMessage.error('获取版本列表失败')
  }
}

const addLog = (message: string, type: 'success' | 'warning' | 'danger' | 'info' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  installLogs.value.push({ time, message, type })
}

const startInstall = async () => {
  currentStep.value = 2
  installProgress.value = 0
  installStatus.value = ''
  installComplete.value = false
  installLogs.value = []

  addLog('开始安装 ' + installForm.value.version, 'info')

  // 模拟安装进度
  const steps = [
    { progress: 20, message: '下载 FRP ' + installForm.value.version, delay: 1000 },
    { progress: 40, message: '解压安装包', delay: 800 },
    { progress: 60, message: '安装二进制文件到 /usr/local/bin', delay: 1000 },
    { progress: 80, message: '创建配置文件模板', delay: 800 },
    { progress: 90, message: '创建 systemd 服务', delay: 800 },
    { progress: 100, message: '安装完成!', delay: 500 }
  ]

  for (const step of steps) {
    await new Promise(resolve => setTimeout(resolve, step.delay))
    installProgress.value = step.progress
    addLog(step.message, 'info')
  }

  // 实际调用安装 API
  try {
    addLog('正在调用系统安装脚本...', 'warning')
    await api.installFRP({
      version: installForm.value.version,
      frp_type: installForm.value.type
    })
    addLog('系统安装完成', 'success')
    installStatus.value = 'success'
  } catch (error: any) {
    addLog('安装失败: ' + (error.response?.data?.error || error.message), 'danger')
    installStatus.value = 'exception'
  }

  installComplete.value = true
}

const nextStep = () => {
  if (currentStep.value < 3) {
    currentStep.value++

    // 在进入步骤2时获取版本列表
    if (currentStep.value === 1) {
      fetchVersions()
    }
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const goToConfig = () => {
  if (installForm.value.type === 'frps') {
    router.push('/frps-config')
  } else {
    router.push('/config')
  }
}

const resetWizard = () => {
  currentStep.value = 0
  envChecked.value = false
  envCheckSuccess.value = false
  installProgress.value = 0
  installStatus.value = ''
  installComplete.value = false
  installLogs.value = []
}
</script>

<style scoped>
.setup-wizard {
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

.step-content {
  margin-top: 40px;
  min-height: 400px;
}

.step-panel {
  padding: 20px;
}

.step-panel h3 {
  font-size: 20px;
  margin-bottom: 10px;
  color: var(--text-color);
}

.step-desc {
  color: var(--text-color-secondary);
  margin-bottom: 20px;
}

.env-check-actions {
  text-align: center;
  padding: 60px 0;
}

.env-results {
  margin-top: 20px;
}

.env-info {
  text-align: left;
  margin-top: 20px;
}

.env-info p {
  margin: 8px 0;
  font-size: 14px;
}

.installed-info {
  margin-top: 10px;
}

.step-actions {
  margin-top: 30px;
  text-align: center;
}

.install-progress {
  max-width: 600px;
  margin: 0 auto;
}

.percentage {
  font-size: 16px;
  font-weight: bold;
}

.install-log {
  margin-top: 30px;
}

.install-log h4 {
  margin-bottom: 10px;
  color: var(--text-color);
}

.log-content {
  background: var(--bg-color);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  padding: 15px;
  max-height: 300px;
  overflow-y: auto;
  font-family: monospace;
  font-size: 13px;
}

.log-line {
  padding: 5px 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

.completion-info {
  width: 100%;
  max-width: 800px;
  margin: 0 auto;
}

.next-steps {
  margin-top: 30px;
  text-align: left;
}

.next-steps h4 {
  margin-bottom: 15px;
  color: var(--text-color);
}

.final-actions {
  margin-top: 30px;
  text-align: center;
}

.final-actions .el-button {
  margin: 0 10px;
}

code {
  background: var(--bg-color);
  padding: 2px 6px;
  border-radius: 3px;
  font-family: monospace;
  font-size: 13px;
}

:deep(.el-steps) {
  margin-bottom: 20px;
}

:deep(.el-alert) {
  text-align: left;
}

:deep(.el-alert ul) {
  margin: 10px 0 0 0;
  padding-left: 20px;
}

:deep(.el-alert li) {
  margin: 5px 0;
}
</style>
