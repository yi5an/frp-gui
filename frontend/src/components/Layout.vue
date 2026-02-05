<template>
  <el-container class="layout-container">
    <el-aside width="200px" class="layout-aside">
      <div class="logo">
        <el-icon :size="32" color="#409EFF">
          <Connection />
        </el-icon>
        <span>FRP GUI</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        class="layout-menu"
        router
      >
        <el-menu-item index="/dashboard">
          <el-icon><Odometer /></el-icon>
          <span>仪表盘</span>
        </el-menu-item>
        <el-menu-item index="/config">
          <el-icon><Setting /></el-icon>
          <span>配置管理</span>
        </el-menu-item>
        <el-menu-item index="/service">
          <el-icon><Service /></el-icon>
          <span>服务管理</span>
        </el-menu-item>
        <el-menu-item index="/settings">
          <el-icon><Tools /></el-icon>
          <span>设置</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="layout-header">
        <div class="header-content">
          <h2>{{ currentTitle }}</h2>
          <div class="header-actions">
            <el-tag :type="frpStore.isServiceRunning ? 'success' : 'danger'">
              {{ frpStore.isServiceRunning ? '服务运行中' : '服务已停止' }}
            </el-tag>
          </div>
        </div>
      </el-header>

      <el-main class="layout-main">
        <slot />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Connection, Odometer, Setting, Service, Tools } from '@element-plus/icons-vue'
import { useFrpStore } from '@/stores/frp'

const route = useRoute()
const frpStore = useFrpStore()

const activeMenu = computed(() => route.path)
const currentTitle = computed(() => route.meta.title as string || 'FRP GUI')

onMounted(() => {
  frpStore.fetchServiceStatus()
})
</script>

<style scoped>
.layout-container {
  height: 100%;
}

.layout-aside {
  background-color: #304156;
  color: #fff;
  overflow: hidden;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px;
  font-size: 20px;
  font-weight: bold;
  color: #fff;
  border-bottom: 1px solid #434a50;
}

.layout-menu {
  border: none;
  background-color: transparent;
}

.layout-menu :deep(.el-menu-item) {
  color: #bfcbd9;
}

.layout-menu :deep(.el-menu-item:hover) {
  background-color: #263445;
}

.layout-menu :deep(.el-menu-item.is-active) {
  background-color: #409EFF !important;
  color: #fff;
}

.layout-header {
  background-color: #fff;
  border-bottom: 1px solid #e6e6e6;
  display: flex;
  align-items: center;
  padding: 0 20px;
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-content h2 {
  margin: 0;
  font-size: 18px;
  color: #303133;
}

.layout-main {
  background-color: #f0f2f5;
  overflow-y: auto;
}
</style>
