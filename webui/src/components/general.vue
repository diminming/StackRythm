<template>
    <el-container class="full_height">
        <el-aside class="full_height">
            <sidebar />
        </el-aside>
        <el-main style="padding: 0.4rem">
            <el-card class="full_height">
                <template #header>
                    <div style="display: inline-block; margin-right: 1rem;">
                        <span style="cursor: pointer;"><el-icon><DArrowLeft /></el-icon></span>
                    </div>
                    <div style="display: inline-block;">
                        <el-breadcrumb :separator-icon="ArrowRight">
                            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
                            <el-breadcrumb-item>Dashboard</el-breadcrumb-item>
                        </el-breadcrumb>
                    </div>
                </template>
                <router-view />
            </el-card>
        </el-main>
    </el-container>
</template>

<script setup lang="js">
import { ArrowRight } from '@element-plus/icons-vue'
import { DArrowLeft } from '@element-plus/icons-vue'
import Sidebar from './sidebar.vue';
</script>

<style scoped lang="scss"></style>