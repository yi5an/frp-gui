<template>
  <div class="layout-wrapper">
    <!-- 左侧菜单栏 -->
    <aside class="left-sidebar">
      <!-- Logo 区域 -->
      <div class="logo-container">
        <img src="/logo.svg" alt="Logo" class="logo-icon" />
      </div>

      <!-- 菜单项 -->
      <nav class="menu-nav">
        <router-link
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          class="menu-item"
          :class="{ 'menu-active': activeMenu === item.path }"
        >
          <el-icon :size="24">
            <component :is="item.icon" />
          </el-icon>
        </router-link>
      </nav>

      <!-- 底部版本号 -->
      <div class="version-footer">
        v{{ version }}
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-content">
      <!-- 面包屑 + 状态栏 -->
      <header class="content-header">
        <div class="breadcrumb-section">
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentTitle }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="status-section">
          <el-tag
            :type="frpStore.isServiceRunning ? 'success' : 'danger'"
            size="small"
            effect="plain"
          >
            <el-icon class="status-icon" :size="14">
              <component :is="frpStore.isServiceRunning ? 'CircleCheck' : 'CircleClose'" />
            </el-icon>
            {{ frpStore.isServiceRunning ? '运行中' : '已停止' }}
          </el-tag>
        </div>
      </header>

      <!-- 页面内容 -->
      <div class="content-body">
        <slot />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  Odometer,
  Setting,
  Service,
  Tools,
  Download,
  MagicStick,
  FolderOpened,
  CircleCheck,
  CircleClose
} from '@element-plus/icons-vue'
import { useFrpStore } from '@/stores/frp'

const route = useRoute()
const frpStore = useFrpStore()

const version = '1.0.0'

const menuItems = [
  { path: '/dashboard', icon: Odometer, title: '仪表盘' },
  { path: '/config', icon: Setting, title: '配置管理' },
  { path: '/service', icon: Service, title: '服务管理' },
  { path: '/setup', icon: MagicStick, title: '安装向导' },
  { path: '/download', icon: Download, title: '安装管理' },
  { path: '/frps-config', icon: FolderOpened, title: 'FRPS 配置' },
  { path: '/settings', icon: Tools, title: '设置' }
]

const activeMenu = computed(() => route.path)
const currentTitle = computed(() => route.meta.title as string || 'FRP GUI')

onMounted(() => {
  frpStore.fetchServiceStatus()
})
</script>

<style scoped>
.layout-wrapper {
  display: flex;
  width: 100%;
  height: 100vh;
  background-color: #f5f7fa;
}

/* 左侧菜单栏 */
.left-sidebar {
  width: 80px;
  background: linear-gradient(180deg, #5A3DAA 0%, #4a32a0 100%);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
  box-shadow: 2px 0 8px rgba(90, 61, 170, 0.1);
  z-index: 100;
}

.logo-container {
  margin-bottom: 30px;
}

.logo-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background-color: rgba(255, 255, 255, 0.2);
  padding: 8px;
}

/* 菜单导航 */
.menu-nav {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  margin: 0 auto;
  border-radius: 12px;
  color: rgba(255, 255, 255, 0.6);
  transition: all 0.3s ease;
  cursor: pointer;
  text-decoration: none;
}

.menu-item:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  transform: scale(1.05);
}

.menu-active {
  background-color: #fff !important;
  color: #5A3DAA !important;
  box-shadow: 0 4px 12px rgba(90, 61, 170, 0.3);
}

/* 底部版本号 */
.version-footer {
  margin-top: auto;
  padding: 12px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  font-weight: 600;
}

/* 主内容区 */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 内容头部 */
.content-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background-color: #fff;
  border-bottom: 1px solid #e8ecf1;
}

.breadcrumb-section {
  flex: 1;
}

.breadcrumb-section :deep(.el-breadcrumb__item) {
  font-size: 14px;
}

.breadcrumb-section :deep(.el-breadcrumb__inner) {
  color: #606266;
  font-weight: 500;
}

.breadcrumb-section :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: #5A3DAA;
}

.status-section {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-icon {
  margin-right: 4px;
}

/* 内容主体 */
.content-body {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}

/* 滚动条美化 */
.content-body::-webkit-scrollbar {
  width: 8px;
}

.content-body::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 4px;
}

.content-body::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 4px;
}

.content-body::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .left-sidebar {
    width: 64px;
  }

  .menu-item {
    width: 40px;
    height: 40px;
  }

  .content-header {
    padding: 12px 16px;
  }

  .content-body {
    padding: 16px;
  }
}
</style>
