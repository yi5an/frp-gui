<template>
  <el-container class="wizard-container">
    <Layout>
      <div class="install-wizard">
        <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><MagicStick /></el-icon>
          <span>FRP 安装向导</span>
        </div>
      </template>

      <!-- 步骤指示器 -->
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="选择类型" />
        <el-step title="安装" />
        <el-step title="配置" />
        <el-step title="完成" />
      </el-steps>

      <!-- 步骤内容 -->
      <div class="step-content">
        <!-- 步骤1: 选择安装类型 -->
        <div v-show="currentStep === 0" class="step-panel">
          <h3>选择要安装的 FRP 类型</h3>
          <p class="step-desc">根据你的需求选择安装 FRP 客户端或服务端</p>

          <el-row :gutter="20" class="type-cards">
            <el-col :span="12">
              <el-card
                :class="['type-card', { selected: installType === 'frpc' }]"
                @click="selectType('frpc')"
                shadow="hover"
              >
                <div class="type-icon">
                  <el-icon :size="60"><Connection /></el-icon>
                </div>
                <h4>FRP 客户端 (frpc)</h4>
                <p>适用于需要内网穿透的场景</p>
                <ul class="feature-list">
                  <li>连接到 FRP 服务器</li>
                  <li>映射本地服务到外网</li>
                  <li>支持 TCP/UDP/HTTP/HTTPS</li>
                </ul>
                <el-button v-if="installType === 'frpc'" type="primary" plain>
                  已选择
                </el-button>
              </el-card>
            </el-col>

            <el-col :span="12">
              <el-card
                :class="['type-card', { selected: installType === 'frps' }]"
                @click="selectType('frps')"
                shadow="hover"
              >
                <div class="type-icon">
                  <el-icon :size="60"><Monitor /></el-icon>
                </div>
                <h4>FRP 服务端 (frps)</h4>
                <p>适用于有公网 IP 的服务器</p>
                <ul class="feature-list">
                  <li>部署在具有公网 IP 的服务器</li>
                  <li>接收客户端连接</li>
                  <li>提供流量转发服务</li>
                </ul>
                <el-button v-if="installType === 'frps'" type="primary" plain>
                  已选择
                </el-button>
              </el-card>
            </el-col>
          </el-row>

          <div class="step-actions">
            <el-button
              type="primary"
              size="large"
              @click="nextStep"
              :disabled="!installType"
            >
              下一步
            </el-button>
          </div>
        </div>

        <!-- 步骤2: 安装 -->
        <div v-show="currentStep === 1" class="step-panel">
          <h3>安装 {{ installType === 'frpc' ? 'FRP 客户端' : 'FRP 服务端' }}</h3>
          <p class="step-desc">选择版本并开始安装</p>

          <el-form label-width="100px" style="max-width: 500px">
            <el-form-item label="当前状态">
              <el-tag v-if="currentStatus" type="success">
                已安装 v{{ currentStatus }}
              </el-tag>
              <el-tag v-else type="info">未安装</el-tag>
            </el-form-item>

            <el-form-item label="选择版本">
              <el-select
                v-model="selectedVersion"
                placeholder="请选择版本"
                style="width: 100%"
                :loading="loadingVersions"
              >
                <el-option
                  v-for="ver in versions"
                  :key="ver"
                  :label="ver"
                  :value="ver"
                />
              </el-select>
            </el-form-item>

            <el-form-item label="版本说明">
              <el-alert type="info" :closable="false">
                <p>推荐使用最新的稳定版本</p>
                <p v-if="selectedVersion" style="margin-top: 8px">
                  即将安装: <strong>{{ selectedVersion }}</strong>
                </p>
              </el-alert>
            </el-form-item>

            <el-form-item>
              <el-button
                type="primary"
                size="large"
                @click="startInstall"
                :loading="installing"
                :disabled="!selectedVersion"
              >
                <el-icon><Download /></el-icon>
                开始安装
              </el-button>
            </el-form-item>
          </el-form>

          <div v-if="installStep > 0" class="install-progress">
            <h4>安装进度</h4>
            <el-steps :active="installStep" finish-status="success" align-center>
              <el-step title="下载中" />
              <el-step title="安装中" />
              <el-step title="完成" />
            </el-steps>
          </div>

          <div class="step-actions">
            <el-button @click="prevStep">上一步</el-button>
            <el-button
              v-if="installComplete"
              type="primary"
              @click="nextStep"
            >
              下一步
            </el-button>
          </div>
        </div>

        <!-- 步骤3: 配置 -->
        <div v-show="currentStep === 2" class="step-panel">
          <h3>配置 {{ installType === 'frpc' ? '客户端' : '服务端' }}</h3>
          <p class="step-desc">填写必要的配置信息</p>

          <!-- FRPC 配置 -->
          <div v-if="installType === 'frpc'" class="config-form">
            <el-form :model="frpcConfig" label-width="120px" style="max-width: 600px">
              <el-divider content-position="left">
                <h4>服务器配置</h4>
              </el-divider>

              <el-form-item label="服务器地址" required>
                <el-input
                  v-model="frpcConfig.serverAddr"
                  placeholder="例如: 123.45.67.89"
                />
              </el-form-item>

              <el-form-item label="服务器端口" required>
                <el-input-number
                  v-model="frpcConfig.serverPort"
                  :min="1"
                  :max="65535"
                  placeholder="7000"
                />
              </el-form-item>

              <el-form-item label="认证Token">
                <el-input
                  v-model="frpcConfig.token"
                  type="password"
                  show-password
                  placeholder="如果服务器设置了Token,请填写"
                />
              </el-form-item>

              <el-divider content-position="left">
                <h4>默认代理规则</h4>
              </el-divider>

              <el-form-item label="添加示例">
                <el-checkbox v-model="addExampleProxy">
                  添加 SSH 端口映射示例 (本地22 → 远程6000)
                </el-checkbox>
              </el-form-item>

              <el-form-item>
                <el-button type="primary" @click="saveConfig" :loading="saving">
                  <el-icon><Select /></el-icon>
                  保存配置
                </el-button>
              </el-form-item>
            </el-form>
          </div>

          <!-- FRPS 配置 -->
          <div v-else class="config-form">
            <el-form :model="frpsConfig" label-width="120px" style="max-width: 600px">
              <el-divider content-position="left">
                <h4>基本配置</h4>
              </el-divider>

              <el-form-item label="绑定端口" required>
                <el-input-number
                  v-model="frpsConfig.bindPort"
                  :min="1"
                  :max="65535"
                />
                <span style="margin-left: 10px; color: #999;">FRP 服务监听端口</span>
              </el-form-item>

              <el-form-item label="认证Token" required>
                <el-input
                  v-model="frpsConfig.token"
                  type="password"
                  show-password
                  placeholder="设置Token以增强安全性"
                />
              </el-form-item>

              <el-divider content-position="left">
                <h4>虚拟主机 (可选)</h4>
              </el-divider>

              <el-form-item label="HTTP端口">
                <el-input-number
                  v-model="frpsConfig.vhostHTTPPort"
                  :min="0"
                  :max="65535"
                  placeholder="80"
                />
              </el-form-item>

              <el-form-item label="HTTPS端口">
                <el-input-number
                  v-model="frpsConfig.vhostHTTPSPort"
                  :min="0"
                  :max="65535"
                  placeholder="443"
                />
              </el-form-item>

              <el-divider content-position="left">
                <h4>Dashboard (可选)</h4>
              </el-divider>

              <el-form-item label="启用Dashboard">
                <el-switch v-model="frpsConfig.enableDashboard" />
              </el-form-item>

              <template v-if="frpsConfig.enableDashboard">
                <el-form-item label="端口">
                  <el-input-number
                    v-model="frpsConfig.dashboardPort"
                    :min="1"
                    :max="65535"
                  />
                </el-form-item>

                <el-form-item label="用户名">
                  <el-input v-model="frpsConfig.dashboardUser" />
                </el-form-item>

                <el-form-item label="密码">
                  <el-input
                    v-model="frpsConfig.dashboardPwd"
                    type="password"
                    show-password
                  />
                </el-form-item>
              </template>

              <el-form-item>
                <el-button type="primary" @click="saveConfig" :loading="saving">
                  <el-icon><Select /></el-icon>
                  保存配置
                </el-button>
              </el-form-item>
            </el-form>
          </div>

          <div class="step-actions">
            <el-button @click="prevStep">上一步</el-button>
            <el-button
              v-if="configSaved"
              type="primary"
              @click="nextStep"
            >
              下一步
            </el-button>
          </div>
        </div>

        <!-- 步骤4: 完成 -->
        <div v-show="currentStep === 3" class="step-panel">
          <el-result
            icon="success"
            title="安装配置完成!"
          >
            <template #sub-title>
              <p>{{ installType === 'frpc' ? '客户端' : '服务端' }}已安装并配置完成</p>
            </template>

            <template #extra>
              <div class="completion-info">
                <el-descriptions :column="1" border>
                  <el-descriptions-item label="安装类型">
                    {{ installType === 'frpc' ? 'FRP 客户端 (frpc)' : 'FRP 服务端 (frps)' }}
                  </el-descriptions-item>
                  <el-descriptions-item label="版本">
                    {{ selectedVersion }}
                  </el-descriptions-item>
                  <el-descriptions-item label="配置文件">
                    <code>/etc/frp/{{ installType }}.toml</code>
                  </el-descriptions-item>
                </el-descriptions>

                <div class="next-actions">
                  <h4>后续操作</h4>
                  <el-card shadow="hover">
                    <p>1. 服务状态</p>
                    <code>
                      {{ serviceStatusMessage }}
                    </code>
                  </el-card>

                  <el-card shadow="hover" style="margin-top: 10px;">
                    <p>2. 查看服务状态</p>
                    <code>
                      sudo systemctl status frp-{{ installType }}
                    </code>
                  </el-card>

                  <el-card shadow="hover" style="margin-top: 10px;">
                    <p>3. 查看日志</p>
                    <code>
                      sudo journalctl -u frp-{{ installType }} -f
                    </code>
                  </el-card>
                </div>

                <div class="final-actions">
                  <el-button size="large" @click="goToService">
                    服务管理
                  </el-button>
                  <el-button size="large" @click="resetWizard">
                    完成向导
                  </el-button>
                </div>
              </div>
            </template>
          </el-result>
        </div>
      </div>
    </el-card>
      </div>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  MagicStick,
  Connection,
  Monitor,
  Download,
  Select
} from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import api, { type ServiceStatus } from '@/api'

const router = useRouter()

const currentStep = ref(0)
const installType = ref('')
const versions = ref([])
const selectedVersion = ref('')
const loadingVersions = ref(false)
const installing = ref(false)
const installStep = ref(0)
const installComplete = ref(false)
const currentStatus = ref('')
const saving = ref(false)
const configSaved = ref(false)
const currentServiceStatus = ref<ServiceStatus | null>(null)

const frpcConfig = ref({
  serverAddr: '',
  serverPort: 7000,
  token: ''
})

const frpsConfig = ref({
  bindPort: 7000,
  token: '',
  vhostHTTPPort: 80,
  vhostHTTPSPort: 443,
  enableDashboard: true,
  dashboardPort: 7500,
  dashboardUser: 'admin',
  dashboardPwd: 'admin'
})

const addExampleProxy = ref(true)

const selectType = (type) => {
  installType.value = type
}

const serviceEnabled = computed(() =>
  Boolean(currentServiceStatus.value?.enabled ?? currentServiceStatus.value?.Enabled)
)

const serviceActive = computed(() => {
  const activeState = currentServiceStatus.value?.activeState ?? currentServiceStatus.value?.ActiveState
  return activeState === 'active'
})

const serviceStatusMessage = computed(() => {
  if (!installType.value) {
    return ''
  }

  if (serviceEnabled.value && serviceActive.value) {
    return `已自动设置开机自启并启动 frp-${installType.value}`
  }

  if (serviceEnabled.value) {
    return `frp-${installType.value} 已设置开机自启，当前未运行`
  }

  return `frp-${installType.value} 已安装完成，请前往服务管理确认启动状态`
})

const fetchVersions = async () => {
  loadingVersions.value = true
  try {
    const response = await api.frp.getVersions()
    versions.value = response.versions || []
    if (versions.value.length > 0) {
      selectedVersion.value = versions.value[0]
    }
  } catch (error) {
    ElMessage.error('获取版本列表失败')
  } finally {
    loadingVersions.value = false
  }
}

const checkCurrentStatus = async () => {
  try {
    const response = await api.frp.getStatus()
    if (installType.value === 'frpc') {
      currentStatus.value = response.frpc?.version || ''
    } else {
      currentStatus.value = response.frps?.version || ''
    }
  } catch (error) {
    console.error('获取状态失败', error)
  }
}

const loadCurrentServiceStatus = async () => {
  if (!installType.value) {
    currentServiceStatus.value = null
    return null
  }

  try {
    const status = await api.service.getStatus(`frp-${installType.value}`)
    currentServiceStatus.value = status
    return status
  } catch (error) {
    currentServiceStatus.value = null
    return null
  }
}

const hasCompletedConfig = async () => {
  if (installType.value === 'frpc') {
    const config = await api.config.get()
    return Boolean(config?.serverAddr && config?.serverPort)
  }

  const config = await api.frps.getConfig()
  const bindPort = config?.bindPort ?? config?.BindPort
  const token = config?.auth?.token ?? config?.Auth?.Token ?? config?.token
  return Boolean(bindPort && token)
}

const syncWizardState = async () => {
  if (!installType.value) {
    return false
  }

  await checkCurrentStatus()

  if (!currentStatus.value) {
    installComplete.value = false
    configSaved.value = false
    currentServiceStatus.value = null
    return false
  }

  selectedVersion.value = currentStatus.value
  installComplete.value = true

  const [configured] = await Promise.all([
    hasCompletedConfig(),
    loadCurrentServiceStatus()
  ])

  configSaved.value = configured
  return configured
}

const startInstall = async () => {
  if (!selectedVersion.value || !installType.value) {
    ElMessage.warning('请先选择版本')
    return
  }

  installing.value = true
  installStep.value = 1

  try {
    await api.frp.install({
      version: selectedVersion.value,
      frp_type: installType.value
    })

    installStep.value = 2
    installComplete.value = true

    ElMessage.success(`${installType.value.toUpperCase()} 安装成功`)

    // 更新当前状态
    await checkCurrentStatus()
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '安装失败')
    installStep.value = 0
  } finally {
    installing.value = false
  }
}

const saveConfig = async () => {
  saving.value = true

  try {
    const serviceName = `frp-${installType.value}`

    if (installType.value === 'frpc') {
      // 保存 frpc 配置
      const config = {
        serverAddr: frpcConfig.value.serverAddr,
        serverPort: frpcConfig.value.serverPort,
        auth: frpcConfig.value.token ? {
          method: 'token',
          token: frpcConfig.value.token
        } : undefined
      }

      await api.config.update(config)

      // 如果需要添加示例
      if (addExampleProxy.value) {
        await api.config.addProxy({
          name: 'ssh',
          type: 'tcp',
          localIP: '127.0.0.1',
          localPort: 22,
          remotePort: 6000
        })
      }
    } else {
      // 保存 frps 配置
      const config = {
        bindPort: frpsConfig.value.bindPort,
        auth: {
          token: frpsConfig.value.token
        },
        vhostHTTPPort: frpsConfig.value.vhostHTTPPort,
        vhostHTTPSPort: frpsConfig.value.vhostHTTPSPort
      }

      if (frpsConfig.value.enableDashboard) {
        Object.assign(config, {
          dashboardAddr: '0.0.0.0',
          dashboardPort: frpsConfig.value.dashboardPort,
          dashboardUser: frpsConfig.value.dashboardUser,
          dashboardPwd: frpsConfig.value.dashboardPwd
        })
      }

      await api.frps.updateConfig(config)
    }

    await api.service.enable(serviceName)
    await api.service.start(serviceName)
    await loadCurrentServiceStatus()

    configSaved.value = true
    ElMessage.success('配置已保存，服务已设置自启动并启动')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '配置保存或服务启动失败')
  } finally {
    saving.value = false
  }
}

const goToService = () => {
  router.push('/service')
}

const nextStep = async () => {
  if (currentStep.value === 0) {
    await Promise.all([
      fetchVersions(),
      syncWizardState()
    ])

    if (currentStatus.value) {
      selectedVersion.value = currentStatus.value
    }

    currentStep.value = configSaved.value ? 3 : 1
    return
  }

  if (currentStep.value < 3) {
    currentStep.value++
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const resetWizard = () => {
  currentStep.value = 0
  installType.value = ''
  selectedVersion.value = ''
  installStep.value = 0
  installComplete.value = false
  currentStatus.value = ''
  configSaved.value = false
  currentServiceStatus.value = null
  frpcConfig.value = {
    serverAddr: '',
    serverPort: 7000,
    token: ''
  }
  frpsConfig.value = {
    bindPort: 7000,
    token: '',
    vhostHTTPPort: 80,
    vhostHTTPSPort: 443,
    enableDashboard: true,
    dashboardPort: 7500,
    dashboardUser: 'admin',
    dashboardPwd: 'admin'
  }
}

onMounted(() => {
  fetchVersions()
})
</script>

<style scoped>
.wizard-container {
  height: 100%;
}

.install-wizard {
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
  min-height: 500px;
}

.step-panel {
  padding: 20px;
}

.step-panel h3 {
  font-size: 20px;
  margin-bottom: 8px;
  color: var(--text-color);
}

.step-desc {
  color: var(--text-color-secondary);
  margin-bottom: 30px;
}

.type-cards {
  margin: 30px 0;
}

.type-card {
  text-align: center;
  cursor: pointer;
  transition: all 0.3s;
  border: 2px solid transparent;
  height: 100%;
}

.type-card:hover {
  transform: translateY(-5px);
}

.type-card.selected {
  border-color: var(--primary-color);
  background: var(--primary-color);
  color: white;
}

.type-icon {
  margin: 20px 0;
  color: var(--primary-color);
}

.type-card.selected .type-icon {
  color: white;
}

.type-card h4 {
  font-size: 18px;
  margin: 15px 0;
}

.type-card p {
  color: var(--text-color-secondary);
  margin-bottom: 15px;
}

.type-card.selected p {
  color: rgba(255, 255, 255, 0.8);
}

.feature-list {
  text-align: left;
  padding-left: 20px;
  margin: 15px 0;
  color: var(--text-color-secondary);
}

.type-card.selected .feature-list {
  color: rgba(255, 255, 255, 0.8);
}

.feature-list li {
  margin: 8px 0;
}

.install-progress {
  margin-top: 30px;
  padding: 20px;
  background: var(--bg-color);
  border-radius: 8px;
}

.install-progress h4 {
  margin-bottom: 15px;
  color: var(--text-color);
}

.config-form {
  max-width: 800px;
  margin: 0 auto;
}

.completion-info {
  width: 100%;
  max-width: 800px;
  margin: 0 auto;
}

.next-actions {
  margin: 30px 0;
  text-align: left;
}

.next-actions h4 {
  margin-bottom: 15px;
  color: var(--text-color);
}

.next-actions code {
  display: block;
  background: var(--bg-color);
  padding: 8px 12px;
  border-radius: 4px;
  font-family: monospace;
  margin-top: 8px;
  color: var(--primary-color);
}

.final-actions {
  margin-top: 30px;
  text-align: center;
}

.final-actions .el-button {
  margin: 0 10px;
}

.step-actions {
  margin-top: 40px;
  text-align: center;
}

:deep(.el-divider__text) {
  font-size: 16px;
  font-weight: 600;
}

:deep(.el-form-item__label) {
  color: var(--text-color);
}
</style>
