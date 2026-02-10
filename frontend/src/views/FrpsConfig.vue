<template>
  <el-container class="frps-config-container">
    <Layout>
      <div class="frps-config-page">
        <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><Setting /></el-icon>
          <span>FRPS 服务器配置</span>
        </div>
      </template>

      <el-form :model="serverConfig" label-width="120px" style="max-width: 600px">
        <el-form-item label="绑定地址">
          <el-input v-model="serverConfig.bindAddr" placeholder="0.0.0.0" />
        </el-form-item>

        <el-form-item label="绑定端口">
          <el-input-number v-model="serverConfig.bindPort" :min="1" :max="65535" />
        </el-form-item>

        <el-form-item label="HTTP 端口">
          <el-input-number v-model="serverConfig.vhostHTTPPort" :min="0" :max="65535" />
        </el-form-item>

        <el-form-item label="HTTPS 端口">
          <el-input-number v-model="serverConfig.vhostHTTPSPort" :min="0" :max="65535" />
        </el-form-item>

        <el-form-item label="Dashboard 地址">
          <el-input v-model="serverConfig.dashboardAddr" placeholder="0.0.0.0" />
        </el-form-item>

        <el-form-item label="Dashboard 端口">
          <el-input-number v-model="serverConfig.dashboardPort" :min="1" :max="65535" />
        </el-form-item>

        <el-form-item label="Dashboard 用户">
          <el-input v-model="serverConfig.dashboardUser" placeholder="admin" />
        </el-form-item>

        <el-form-item label="Dashboard 密码">
          <el-input v-model="serverConfig.dashboardPwd" type="password" show-password />
        </el-form-item>

        <el-form-item label="认证 Token">
          <el-input v-model="authToken" type="password" show-password placeholder="设置认证令牌" />
        </el-form-item>

        <el-form-item label="子域名">
          <el-input v-model="serverConfig.subdomainHost" placeholder="example.com" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="saveServerConfig" :loading="saving">
            <el-icon><Select /></el-icon>
            保存配置
          </el-button>
          <el-button @click="reloadService" :loading="reloading">
            <el-icon><RefreshRight /></el-icon>
            重载服务
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="never" style="margin-top: 20px">
      <template #header>
        <div class="card-header">
          <el-icon :size="20"><List /></el-icon>
          <span>代理规则</span>
          <el-button
            type="primary"
            size="small"
            style="margin-left: auto"
            @click="showAddProxyDialog"
          >
            <el-icon><Plus /></el-icon>
            添加规则
          </el-button>
        </div>
      </template>

      <div v-loading="loading">
        <el-empty v-if="proxies.length === 0" description="暂无代理规则" />

        <el-table :data="proxies" style="width: 100%" v-else>
          <el-table-column prop="name" label="名称" width="180" />
          <el-table-column prop="type" label="类型" width="120">
            <template #default="scope">
              <el-tag :type="getProxyTypeColor(scope.row.type)" size="small">
                {{ scope.row.type }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="subdomain" label="子域名" width="180" />
          <el-table-column label="操作" width="200">
            <template #default="scope">
              <el-button
                type="primary"
                size="small"
                @click="editProxy(scope.row)"
              >
                编辑
              </el-button>
              <el-button
                type="danger"
                size="small"
                @click="deleteProxy(scope.row.name)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>

    <!-- 添加/编辑代理对话框 -->
    <el-dialog
      v-model="proxyDialogVisible"
      :title="editingProxy ? '编辑代理规则' : '添加代理规则'"
      width="500px"
    >
      <el-form :model="proxyForm" label-width="100px">
        <el-form-item label="名称">
          <el-input v-model="proxyForm.name" :disabled="editingProxy" />
        </el-form-item>

        <el-form-item label="类型">
          <el-select v-model="proxyForm.type" placeholder="请选择类型">
            <el-option label="HTTP" value="http" />
            <el-option label="HTTPS" value="https" />
            <el-option label="TCP" value="tcp" />
            <el-option label="UDP" value="udp" />
          </el-select>
        </el-form-item>

        <el-form-item label="子域名">
          <el-input v-model="proxyForm.subdomain" placeholder="例如: app" />
        </el-form-item>

        <el-form-item label="域名列表">
          <el-input
            v-model="domainsText"
            type="textarea"
            :rows="3"
            placeholder="每行一个域名"
          />
        </el-form-item>

        <el-form-item label="路由地址">
          <el-input v-model="routerText" type="textarea" :rows="3" placeholder="每行一个地址" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="proxyDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveProxy">确定</el-button>
      </template>
    </el-dialog>
      </div>
    </Layout>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Setting,
  List,
  Plus,
  Select,
  RefreshRight
} from '@element-plus/icons-vue'
import Layout from '@/components/Layout.vue'
import api from '@/api'

const serverConfig = ref({
  bindAddr: '',
  bindPort: 7000,
  vhostHTTPPort: 0,
  vhostHTTPSPort: 0,
  dashboardAddr: '',
  dashboardPort: 7500,
  dashboardUser: '',
  dashboardPwd: '',
  subdomainHost: ''
})
const authToken = ref('')
const proxies = ref([])
const loading = ref(false)
const saving = ref(false)
const reloading = ref(false)
const proxyDialogVisible = ref(false)
const editingProxy = ref(null)

const proxyForm = ref({
  name: '',
  type: 'http',
  subdomain: '',
  domains: [],
  locations: []
})

const domainsText = computed({
  get: () => proxyForm.value.domains.join('\n'),
  set: (val) => {
    proxyForm.value.domains = val.split('\n').filter(d => d.trim())
  }
})

const routerText = computed({
  get: () => proxyForm.value.locations.join('\n'),
  set: (val) => {
    proxyForm.value.locations = val.split('\n').filter(l => l.trim())
  }
})

const fetchConfig = async () => {
  loading.value = true
  try {
    const data = await api.frps.getConfig()
    // 处理后端返回的 PascalCase 数据结构
    serverConfig.value = {
      bindAddr: data.BindAddr || data.bindAddr || '',
      bindPort: data.BindPort || data.bindPort || 7000,
      vhostHTTPPort: data.VhostHTTP || data.vhostHTTP || 0,
      vhostHTTPSPort: data.VhostHTTPS || data.vhostHTTPS || 0,
      dashboardAddr: data.WebServer?.Addr || data.dashboardAddr || '0.0.0.0',
      dashboardPort: data.WebServer?.Port || data.dashboardPort || 7500,
      dashboardUser: data.WebServer?.User || data.dashboardUser || 'admin',
      dashboardPwd: data.WebServer?.Password || data.dashboardPwd || 'admin',
      subdomainHost: data.SubDomain || data.subdomainHost || ''
    }
    authToken.value = data?.Auth?.Token || data?.auth?.token || ''
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '获取配置失败')
  } finally {
    loading.value = false
  }
}

const fetchProxies = async () => {
  loading.value = true
  try {
    const data = await api.frps.getProxies()
    proxies.value = data.proxies || []
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '获取代理列表失败')
  } finally {
    loading.value = false
  }
}

const saveServerConfig = async () => {
  saving.value = true
  try {
    // 将 camelCase 转换为后端期望的 PascalCase 格式
    const config = {
      BindAddr: serverConfig.value.bindAddr,
      BindPort: serverConfig.value.bindPort,
      VhostHTTP: serverConfig.value.vhostHTTPPort,
      VhostHTTPS: serverConfig.value.vhostHTTPSPort,
      WebServer: {
        Addr: serverConfig.value.dashboardAddr,
        Port: serverConfig.value.dashboardPort,
        User: serverConfig.value.dashboardUser,
        Password: serverConfig.value.dashboardPwd
      },
      Auth: {
        Token: authToken.value
      },
      SubDomain: serverConfig.value.subdomainHost
    }
    await api.frps.updateConfig(config)
    ElMessage.success('配置保存成功')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '保存配置失败')
  } finally {
    saving.value = false
  }
}

const reloadService = async () => {
  reloading.value = true
  try {
    await api.frps.reload()
    ElMessage.success('服务重载成功')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '重载服务失败')
  } finally {
    reloading.value = false
  }
}

const showAddProxyDialog = () => {
  editingProxy.value = null
  proxyForm.value = {
    name: '',
    type: 'http',
    subdomain: '',
    domains: [],
    locations: []
  }
  proxyDialogVisible.value = true
}

const editProxy = (proxy) => {
  editingProxy.value = proxy
  proxyForm.value = { ...proxy }
  proxyDialogVisible.value = true
}

const saveProxy = async () => {
  try {
    if (editingProxy.value) {
      await api.frps.updateProxy(editingProxy.value.name, proxyForm.value)
      ElMessage.success('代理规则更新成功')
    } else {
      await api.frps.addProxy(proxyForm.value)
      ElMessage.success('代理规则添加成功')
    }
    proxyDialogVisible.value = false
    await fetchProxies()
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}

const deleteProxy = async (name) => {
  try {
    await ElMessageBox.confirm('确定要删除此代理规则吗?', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await api.frps.deleteProxy(name)
    ElMessage.success('代理规则删除成功')
    await fetchProxies()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '删除失败')
    }
  }
}

const getProxyTypeColor = (type) => {
  const colors = {
    tcp: 'success',
    udp: 'primary',
    http: 'warning',
    https: 'danger'
  }
  return colors[type] || ''
}

onMounted(() => {
  fetchConfig()
  fetchProxies()
})
</script>

<style scoped>
.frps-config-container {
  height: 100%;
}

.frps-config-page {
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

:deep(.el-form-item__label) {
  color: var(--text-color);
}

:deep(.el-input-number) {
  width: 100%;
}
</style>
