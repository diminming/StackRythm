<template>
    <el-menu class="sidebar" router>
        <el-menu-item index="/dashboard">
            <div class="brand">
                <span style="" >仪表盘</span>
            </div>
        </el-menu-item>
        <el-menu-item-group title="基础设施">
            <el-menu-item index="/target_grp">
                对象分组
            </el-menu-item>
            <el-menu-item index="/target">
                监管对象
            </el-menu-item>
        </el-menu-item-group>
        <el-menu-item-group title="系统管理">
            <el-menu-item index="3-1">
                用户管理
            </el-menu-item>
            <el-menu-item index="3-2">
                角色管理
            </el-menu-item>
            <el-menu-item index="3-3">
                权限管理
            </el-menu-item>
        </el-menu-item-group>
    </el-menu>
</template>

<script setup lang="js">
</script>

<style scoped lang="scss">

.sidebar {
    height: 100%;
    width: 100%;
}

</style>