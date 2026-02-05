import axios from 'axios'
import type { AxiosInstance, AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'

// 创建 axios 实例
const request: AxiosInstance = axios.create({
  baseURL: '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    return config
  },
  (error) => {
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse) => {
    return response.data
  },
  (error) => {
    const message = error.response?.data?.error || error.message || '请求失败'
    ElMessage.error(message)
    return Promise.reject(error)
  }
)

// API 接口定义
export interface ProxyConfig {
  name: string
  type: string
  localIP?: string
  localPort: number
  remotePort?: number
  customDomains?: string[]
  subdomain?: string
  healthCheck?: {
    type?: string
    url?: string
    intervalSeconds?: number
    timeoutSeconds?: number
    maxFailed?: number
  }
}

export interface CommonConfig {
  serverAddr: string
  serverPort: number
  auth?: {
    method: string
    token: string
  }
  transport?: {
    protocol: string
  }
}

export interface ServiceStatus {
  name: string
  loadState: string
  activeState: string
  subState: string
  description: string
  enabled: boolean
  mainPID: number
  memoryCurrent: number
}

// API 方法
export const api = {
  // 健康检查
  health: () => request.get<{ status: string }>('/health'),

  // 版本信息
  version: () => request.get('/version'),

  // Systemd 服务管理
  service: {
    getStatus: (service: string = 'frpc') =>
      request.get<ServiceStatus>(`/service/status?service=${service}`),
    start: (serviceName: string) =>
      request.post('/service/start', { service_name: serviceName }),
    stop: (serviceName: string) =>
      request.post('/service/stop', { service_name: serviceName }),
    restart: (serviceName: string) =>
      request.post('/service/restart', { service_name: serviceName }),
    enable: (serviceName: string) =>
      request.post('/service/enable', { service_name: serviceName }),
    disable: (serviceName: string) =>
      request.post('/service/disable', { service_name: serviceName }),
    getLogs: (service: string = 'frpc') =>
      request.get(`/service/logs?service=${service}`)
  },

  // 配置管理
  config: {
    get: () => request.get<CommonConfig>('/config'),
    update: (config: CommonConfig) =>
      request.put('/config', config),
    getProxies: () =>
      request.get<{ proxies: ProxyConfig[]; count: number }>('/config/proxies'),
    addProxy: (proxy: ProxyConfig) =>
      request.post('/config/proxies', proxy),
    updateProxy: (id: string, proxy: ProxyConfig) =>
      request.put(`/config/proxies/${id}`, proxy),
    deleteProxy: (id: string) =>
      request.delete(`/config/proxies/${id}`),
    apply: (serviceName: string = 'frpc') =>
      request.post('/config/apply', { service_name: serviceName })
  },

  // FRP 管理
  frp: {
    getVersions: () => request.get<{ versions: string[] }>('/frp/versions'),
    install: (data: { version: string; frp_type?: string }) =>
      request.post('/frp/install', data),
    getStatus: () => request.get('/frp/status')
  },

  // FRPS 配置管理
  frps: {
    getConfig: () => request.get<any>('/frps/config'),
    updateConfig: (config: any) =>
      request.put('/frps/config', config),
    getProxies: () =>
      request.get<{ proxies: any[]; count: number }>('/frps/proxies'),
    addProxy: (proxy: any) =>
      request.post('/frps/proxies', proxy),
    updateProxy: (id: string, proxy: any) =>
      request.put(`/frps/proxies/${id}`, proxy),
    deleteProxy: (id: string) =>
      request.delete(`/frps/proxies/${id}`),
    reload: () =>
      request.post('/frps/reload')
  }
}

// 导出便捷方法
export const getAvailableVersions = () => request.get<{ versions: string[] }>('/frp/versions')
export const installFRP = (data: { version: string; frp_type?: string }) => request.post('/frp/install', data)
export const getFRPStatus = () => request.get('/frp/status')
export const getFrpsConfig = () => request.get<any>('/frps/config')
export const updateFrpsConfig = (config: any) => request.put('/frps/config', config)
export const getFrpsProxies = () => request.get<{ proxies: any[]; count: number }>('/frps/proxies')
export const addFrpsProxy = (proxy: any) => request.post('/frps/proxies', proxy)
export const updateFrpsProxy = (id: string, proxy: any) => request.put(`/frps/proxies/${id}`, proxy)
export const deleteFrpsProxy = (id: string) => request.delete(`/frps/proxies/${id}`)
export const reloadFrps = () => request.post('/frps/reload')


export default request
