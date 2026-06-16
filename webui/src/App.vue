<template>
  <div class="common-layout full_height">
    <el-container class="full_height">
      <el-header>
        <el-menu class="sidebar" mode="horizontal" :ellipsis="false" router >
          <el-menu-item index="/">
            <div class="brand">
              <el-icon class="brand-icon">
                <Monitor />
              </el-icon>
              <span style="font-weight: bold;font-size: 1.2rem;">StackRythm</span>
            </div>
          </el-menu-item>

          <el-menu-item index="/dashboard">
            常规
          </el-menu-item>

          <el-menu-item index="/topo">
            拓扑
          </el-menu-item>
         
          <el-menu-item h="full" @click="toggleDark()">
            <button class="menu-btn" style="height: var(--el-menu-item-height)">
              <el-icon class="menu-icon">
                <component :is="isDark ? Moon : Sunny" />
              </el-icon>
            </button>
          </el-menu-item>

          <el-menu-item h="full">
            <a class="menu-link" href="/" target="_blank">
              <el-icon class="menu-icon">
                <Link />
              </el-icon>
            </a>
          </el-menu-item>
        </el-menu>
      </el-header>

      <el-main class="app-main">
        <router-view />
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="js">
import { useDark, useToggle } from '@vueuse/core'
import { Link, Monitor, Moon, Sunny } from '@element-plus/icons-vue'

const isDark = useDark()
const toggleDark = useToggle(isDark)
</script>

<style scoped lang="scss">
header.el-header {
  padding: 0;
}

.app-main {
  padding: 0;
  overflow: hidden;
}

.sidebar {
  &.el-menu--horizontal > .el-menu-item:nth-child(1) {
    margin-right: auto;
  }
}

</style>