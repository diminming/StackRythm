<template>
    <div class="op-bar">
        <el-button type="primary" @click="openEditWindow = !openEditWindow">新建</el-button>
        <el-input v-model="keyword" size="default" placeholder="请输入关键词..." style="width: 30%;">
            <template #append>
                <el-button type="primary" :icon="Search" />
            </template>
        </el-input>
    </div>
    <el-table :data="tableData" style="width: 100%;margin-top: 1rem;" :size="'default'" :stripe="true" :border="true">
        <el-table-column label="分组标识" prop="identity" />
        <el-table-column label="分组名称" prop="name" />
        <el-table-column label="更新时间" prop="updateTimestamp" width="200">
            <template #default="scope">
                {{ new Date(scope.row.updateTimestamp).toLocaleString() }}
            </template>
        </el-table-column>
        <el-table-column label="创建时间" prop="createTimestamp" width="200">
            <template #default="scope">
                {{ new Date(scope.row.createTimestamp).toLocaleString() }}
            </template>
        </el-table-column>
        <!-- @vue-generic {User} -->
        <el-table-column align="right" width="200">
            <template #default="scope">
                <el-button size="small" @click="handleEdit(scope.$index, scope.row)">
                    编辑
                </el-button>
                <el-button size="small" type="danger" @click="handleDelete(scope.$index, scope.row)">
                    删除
                </el-button>
            </template>
        </el-table-column>
    </el-table>
    <div style="margin-top: 0.5rem; display: flex; justify-content: flex-end;">
        <el-pagination size="small" v-model:current-page="pagination.currentPage"
            v-model:page-size="pagination.pageSize" :page-sizes="pagination.pageSizes" :background="true"
            layout="total, sizes, prev, pager, next, jumper" :total="pagination.total" @size-change="handleSizeChange"
            @current-change="handleCurrentChange" />
    </div>
    <el-drawer v-model="openEditWindow" direction="rtl" resizable title="新建分组" :size="'30%'">
        <el-form style="" :model="targetGrp" label-width="auto" label-position="top" size="default" :rules="rules"
            ref="ruleFormRef">
            <el-form-item label="分组标识" prop="identity">
                <el-input v-model="targetGrp.identity" placeholder="请输入分组标识" @keyup.enter="clickSubmit" />
            </el-form-item>
            <el-form-item label="分组名称" prop="name">
                <el-input v-model="targetGrp.name" placeholder="请输入分组名称" @keyup.enter="clickSubmit" />
            </el-form-item>
        </el-form>
        <template #footer>
            <div style="flex: auto" @keyup.enter="clickSubmit">
                <el-button @click="clickCancel">取消</el-button>
                <el-button type="primary" @click="clickSubmit(ruleFormRef)">提交</el-button>
            </div>
        </template>
    </el-drawer>
</template>

<script lang="js" setup>
import { ref, reactive, onMounted } from 'vue'
import { TargetGroup } from '@/scripts/target_group'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search } from '@element-plus/icons-vue'

const openEditWindow = ref(false), keyword = ref(''), ruleFormRef = ref()
const targetGrp = reactive(new TargetGroup('', ''))
const pagination = reactive({
    currentPage: 1,
    pageSize: 15,
    pageSizes: [15, 20, 30, 50],
    total: 0,
})
const tableData = ref([])

const rules = reactive({
    identity: [
        { required: true, message: '请输入分组标识', trigger: 'blur' },
        { min: 3, max: 20, message: '长度请控制在 3-20', trigger: 'blur' },
    ],
    name: [
        { required: true, message: '请输入分组名称', trigger: 'blur' },
        { min: 3, max: 50, message: '长度请控制在 3-50', trigger: 'blur' },
    ],
})

const clickCancel = () => {
    Object.assign(targetGrp, new TargetGroup('', ''))
    openEditWindow.value = false
}

const clickSubmit = () => {
    ruleFormRef.value.validate((valid) => {
        if (valid) {
            targetGrp.create().then(() => {
                ElMessage.success('创建成功')
                clickCancel()
                queryTargetGroups()
            })
        }
    })

}

const queryTargetGroups = () => {
    TargetGroup.queryByPage(pagination.currentPage, pagination.pageSize).then((res) => {
        const data = res.data
        tableData.value = data["lst"] || []
        pagination.total = data["total"] || 0
    })
}

const handleSizeChange = (newSize) => {
    pagination.pageSize = newSize
    queryTargetGroups()
}

const handleCurrentChange = (newPage) => {
    pagination.currentPage = newPage
    queryTargetGroups()
}

const handleDelete = (index, row) => {
    ElMessageBox.confirm(
        `是否确认删除该分组：${row.name}？`,
        'Warning',
        {
            confirmButtonText: '确认',
            cancelButtonText: '取消',
            type: 'warning',
        }
    ).then(() => {
        TargetGroup.delete(row.id).then(() => {
            ElMessage.success('删除成功')
            queryTargetGroups()
        })
    }).catch(() => {
        ElMessage({
            type: 'info',
            message: '删除取消',
        })
    })
}

onMounted(() => {
    // 初始化数据或执行其他操作
    queryTargetGroups()
})
</script>

<style scoped lang="scss">
.op-bar {
    display: flex;
    justify-content: space-between;
    // margin-bottom: 1rem;
}
</style>