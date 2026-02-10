<template>
  <el-container class="config-container">
    <Layout>
      <el-row :gutter="20" class="config-content">
        <!-- 服务器配置 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <span>服务器配置</span>
            </template>
            <el-form :model="serverConfig" label-width="120px" style="max-width: 600px">
              <el-form-item label="服务器地址">
                <el-input v-model="serverConfig.serverAddr" placeholder="请输入服务器地址" />
              </el-form-item>
              <el-form-item label="服务器端口">
                <el-input-number v-model="serverConfig.serverPort" :min="1" :max="65535" />
              </el-form-item>
              <el-form-item label="认证方式">
                <el-select v-model="authMethod" style="width: 200px">
                  <el-option label="Token" value="token" />
                  <el-option label="无" value="none" />
                </el-select>
              </el-form-item>
              <el-form-item v-if="authMethod === 'token'" label="Token">
                <el-input v-model="authToken" type="password" show-password placeholder="请输入 Token" />
              </el-form-item>
              <el-form-item label="传输协议">
                <el-select v-model="transportProtocol" style="width: 200px">
                  <el-option label="TCP" value="tcp" />
                  <el-option label="WebSocket" value="websocket" />
                  <el-option label="quic" value="quic" />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="handleSaveServerConfig" :loading="loading">
                  保存配置
                </el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </el-col>

        <!-- 代理规则 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <template #header>
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span>代理规则</span>
                <el-button type="primary" :icon="Plus" @click="showAddDialog">
                  添加代理
                </el-button>
              </div>
            </template>
            <el-table :data="proxies" style="width: 100%">
              <el-table-column prop="name" label="名称" width="150" />
              <el-table-column prop="type" label="类型" width="100">
                <template #default="{ row }">
                  <el-tag>{{ row.type.toUpperCase() }}</el-tag>
                </template>
              </el-table-column>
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
              <el-table-column label="操作" width="150" fixed="right">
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

        <!-- 应用配置 -->
        <el-col :span="24">
          <el-card shadow="hover">
            <el-alert
              title="修改配置后,需要点击应用并重启服务才能生效"
              type="warning"
              :closable="false"
              show-icon
              style="margin-bottom: 20px"
            />
            <el-button type="primary" :icon="Check" @click="handleApply" :loading="loading">
              应用配置并重启
            </el-button>
          </el-card>
        </el-col>
      </el-row>
    </Layout>

    <!-- 添加/编辑代理对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="editingProxy ? '编辑代理' : '添加代理'"
      width="600px"
    >
      <el-form :model="proxyForm" label-width="120px">
        <el-form-item label="代理名称">
          <el-input v-model="proxyForm.name" placeholder="请输入代理名称" :disabled="editingProxy !== null" />
        </el-form-item>
        <el-form-item label="代理类型">
          <el-select v-model="proxyForm.type" style="width: 100%">
            <el-option label="TCP" value="tcp" />
            <el-option label="UDP" value="udp" />
            <el-option label="HTTP" value="http" />
            <el-option label="HTTPS" value="https" />
          </el-select>
        </el-form-item>
        <el-form-item label="本地 IP">
          <el-input v-model="proxyForm.localIP" placeholder="默认为 0.0.0.0" />
        </el-form-item>
        <el-form-item label="本地端口">
          <el-input-number v-model="proxyForm.localPort" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item v-if="proxyForm.type === 'tcp' || proxyForm.type === 'udp'" label="远程端口">
          <el-input-number v-model="proxyForm.remotePort" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item v-if="proxyForm.type === 'http' || proxyForm.type === 'https'" label="自定义域名">
          <el-input v-model="customDomainInput" placeholder="多个域名用逗号分隔" />
        </el-form-item>
        <el-form-item v-if="proxyForm.type === 'http' || proxyForm.type === 'https'" label="子域名">
          <el-input v-model="proxyForm.subdomain" placeholder="请输入子域名" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSaveProxy" :loading="loading">确定</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Check } from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import { useFrpStore } from '@/stores/frp'
import { storeToRefs } from 'pinia'

const frpStore = useFrpStore()

// 使用 storeToRefs 保持响应性
const { config, proxies, loading } = storeToRefs(frpStore)

// 服务器配置
const serverConfig = ref({
  serverAddr: '',
  serverPort: 7000,
  auth: {
    method: 'token',
    token: ''
  },
  transport: {
    protocol: 'tcp'
  }
})

const authMethod = ref('token')
const transportProtocol = ref('tcp')
const authToken = ref('')

// 代理表单
const dialogVisible = ref(false)
const editingProxy = ref(null)
const proxyForm = ref({
  name: '',
  type: 'tcp',
  localIP: '0.0.0.0',
  localPort: 0,
  remotePort: 0,
  customDomains: [],
  subdomain: ''
})

const customDomainInput = computed({
  get: () => proxyForm.value.customDomains?.join(', ') || '',
  set: (val) => {
    proxyForm.value.customDomains = val.split(',').map(s => s.trim()).filter(s => s)
  }
})

onMounted(async () => {
  try {
    console.log('[Config] onMounted 开始')
    await frpStore.fetchConfig()
    console.log('[Config] fetchConfig 完成')
    console.log('[Config] store.config.value:', config.value)

    serverConfig.value = { ...config.value }
    console.log('[Config] serverConfig.value 赋值后:', serverConfig.value)

    authMethod.value = config.value.auth?.method || 'token'
    authToken.value = config.value.auth?.token || ''
    transportProtocol.value = config.value.transport?.protocol || 'tcp'

    console.log('[Config] authMethod:', authMethod.value)
    console.log('[Config] authToken:', authToken.value)
    console.log('[Config] transportProtocol:', transportProtocol.value)

    await frpStore.fetchProxies()
    console.log('[Config] fetchProxies 完成')
  } catch (error) {
    console.error('[Config] 加载配置失败:', error)
    ElMessage.error('加载配置失败')
  }
})

async function handleSaveServerConfig() {
  try {
    const configToSave = {
      serverAddr: serverConfig.value.serverAddr,
      serverPort: serverConfig.value.serverPort,
      auth: {
        method: authMethod.value,
        token: authToken.value
      },
      transport: {
        protocol: transportProtocol.value
      }
    }
    await frpStore.updateConfig(configToSave)
    ElMessage.success('配置保存成功')
  } catch (error) {
    ElMessage.error('配置保存失败')
  }
}

function showAddDialog() {
  editingProxy.value = null
  proxyForm.value = {
    name: '',
    type: 'tcp',
    localIP: '0.0.0.0',
    localPort: 0,
    remotePort: 0,
    customDomains: [],
    subdomain: ''
  }
  dialogVisible.value = true
}

function handleEdit(proxy) {
  editingProxy.value = proxy.name
  proxyForm.value = { ...proxy }
  dialogVisible.value = true
}

async function handleSaveProxy() {
  try {
    if (editingProxy.value) {
      await frpStore.updateProxy(editingProxy.value, proxyForm.value)
      ElMessage.success('代理更新成功')
    } else {
      await frpStore.addProxy(proxyForm.value)
      ElMessage.success('代理添加成功')
    }
    dialogVisible.value = false
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

async function handleDelete(proxy) {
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

async function handleApply() {
  try {
    await ElMessageBox.confirm('应用配置将重启服务,确定继续吗?', '提示', {
      type: 'warning'
    })
    await frpStore.applyConfig('frpc')
    ElMessage.success('配置已应用,服务正在重启')
  } catch (error) {
    // 用户取消
  }
}
</script>

<style scoped>
.config-container {
  height: 100%;
}

.config-content {
  padding: 20px;
}
</style>
