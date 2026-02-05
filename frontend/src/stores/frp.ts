import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api, { type CommonConfig, type ProxyConfig, type ServiceStatus } from '@/api'

export const useFrpStore = defineStore('frp', () => {
  // State
  const config = ref<CommonConfig>({
    serverAddr: '127.0.0.1',
    serverPort: 7000,
    auth: {
      method: 'token',
      token: ''
    },
    transport: {
      protocol: 'tcp'
    }
  })

  const proxies = ref<ProxyConfig[]>([])
  const serviceStatus = ref<ServiceStatus | null>(null)
  const logs = ref<string>('')
  const loading = ref(false)

  // Getters
  const activeProxies = computed(() => proxies.value.filter(p => p))
  const proxyCount = computed(() => proxies.value.length)
  const isServiceRunning = computed(() =>
    serviceStatus.value?.activeState === 'active'
  )

  // Actions
  async function fetchConfig() {
    try {
      loading.value = true
      const data = await api.config.get()
      config.value = data
    } catch (error) {
      console.error('Failed to fetch config:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function updateConfig(newConfig: CommonConfig) {
    try {
      loading.value = true
      await api.config.update(newConfig)
      config.value = newConfig
    } catch (error) {
      console.error('Failed to update config:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function fetchProxies() {
    try {
      loading.value = true
      const data = await api.config.getProxies()
      proxies.value = data.proxies
    } catch (error) {
      console.error('Failed to fetch proxies:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function addProxy(proxy: ProxyConfig) {
    try {
      loading.value = true
      await api.config.addProxy(proxy)
      await fetchProxies()
    } catch (error) {
      console.error('Failed to add proxy:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function updateProxy(id: string, proxy: ProxyConfig) {
    try {
      loading.value = true
      await api.config.updateProxy(id, proxy)
      await fetchProxies()
    } catch (error) {
      console.error('Failed to update proxy:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function deleteProxy(id: string) {
    try {
      loading.value = true
      await api.config.deleteProxy(id)
      await fetchProxies()
    } catch (error) {
      console.error('Failed to delete proxy:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function applyConfig(serviceName: string = 'frpc') {
    try {
      loading.value = true
      await api.config.apply(serviceName)
    } catch (error) {
      console.error('Failed to apply config:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function fetchServiceStatus(service: string = 'frpc') {
    try {
      const data = await api.service.getStatus(service)
      serviceStatus.value = data
    } catch (error) {
      console.error('Failed to fetch service status:', error)
      throw error
    }
  }

  async function startService(serviceName: string) {
    try {
      loading.value = true
      await api.service.start(serviceName)
      await fetchServiceStatus(serviceName)
    } catch (error) {
      console.error('Failed to start service:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function stopService(serviceName: string) {
    try {
      loading.value = true
      await api.service.stop(serviceName)
      await fetchServiceStatus(serviceName)
    } catch (error) {
      console.error('Failed to stop service:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function restartService(serviceName: string) {
    try {
      loading.value = true
      await api.service.restart(serviceName)
      await fetchServiceStatus(serviceName)
    } catch (error) {
      console.error('Failed to restart service:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function enableService(serviceName: string) {
    try {
      loading.value = true
      await api.service.enable(serviceName)
      await fetchServiceStatus(serviceName)
    } catch (error) {
      console.error('Failed to enable service:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function disableService(serviceName: string) {
    try {
      loading.value = true
      await api.service.disable(serviceName)
      await fetchServiceStatus(serviceName)
    } catch (error) {
      console.error('Failed to disable service:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  async function fetchLogs(service: string = 'frpc') {
    try {
      const data = await api.service.getLogs(service)
      logs.value = data.logs || ''
    } catch (error) {
      console.error('Failed to fetch logs:', error)
      throw error
    }
  }

  return {
    // State
    config,
    proxies,
    serviceStatus,
    logs,
    loading,
    // Getters
    activeProxies,
    proxyCount,
    isServiceRunning,
    // Actions
    fetchConfig,
    updateConfig,
    fetchProxies,
    addProxy,
    updateProxy,
    deleteProxy,
    applyConfig,
    fetchServiceStatus,
    startService,
    stopService,
    restartService,
    enableService,
    disableService,
    fetchLogs
  }
})
