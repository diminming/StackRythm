<template>
	<div class="op-bar">
		<el-button type="primary" @click="openCreate">新建</el-button>
	</div>
	<el-table :data="tableData" style="width: 100%;margin-top: 1rem;" :size="'default'" :stripe="true" :border="true">
		<el-table-column label="对象标识" prop="targetId">
            <template #default="scope">
                <el-tooltip :content="`点击查看对象 ${scope.row.targetName}(${scope.row.targetId})`" placement="top">
                      <el-link underline="always" :href="`/target/${scope.row.targetId}/dashboard`">{{ scope.row.targetId }}</el-link>
                </el-tooltip>
            </template>
        </el-table-column>
		<el-table-column label="对象名称" prop="targetName" >
            <template #default="scope">
                <el-tooltip :content="`点击查看对象 ${scope.row.targetName}(${scope.row.targetId})`" placement="top">
                      <el-link underline="always" :href="`/target/${scope.row.targetId}/dashboard`">{{ scope.row.targetName }}</el-link>
                </el-tooltip>
            </template>
        </el-table-column>
		<el-table-column label="对象类型" prop="targetCategory" width="140" />
		<el-table-column label="所属分组" >
			<template #default="scope">
				<el-tooltip :content="(scope.row.targetGroups || []).map((item) => item.name).join('、')" placement="top">
					<div class="group-tags-cell">
						<el-tag v-for="item in (scope.row.targetGroups || [])" :key="item.id" class="group-tag-item">
							{{ item.name }}
						</el-tag>
					</div>
				</el-tooltip>
			</template>
		</el-table-column>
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
		<el-table-column align="right" width="160">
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
	<el-drawer v-model="openEditWindow" direction="rtl" resizable :title="isEditMode ? '编辑对象' : '新建对象'" :size="'35%'">
		<el-form :model="target" label-width="auto" label-position="top" size="default" :rules="rules" ref="ruleFormRef">
			<el-form-item label="对象标识" prop="targetId">
				<el-input v-model="target.targetId" placeholder="请输入对象标识" @keyup.enter="clickSubmit" />
			</el-form-item>
			<el-form-item label="对象名称" prop="targetName">
				<el-input v-model="target.targetName" placeholder="请输入对象名称" @keyup.enter="clickSubmit" />
			</el-form-item>
			<el-form-item label="对象类型" prop="targetCategory">
				<el-select v-model="target.targetCategory" placeholder="请选择对象类型" style="width: 100%">
					<el-option label="Linux" value="Linux" />
				</el-select>
			</el-form-item>
			<el-form-item label="所属分组" prop="groups">
				<div style="width: 100%; display: flex; flex-direction: column; gap: 10px;">
					<el-button plain @click="openGroupSelector">选择分组</el-button>
					<div>
						<el-tag v-for="item in target.groups" :key="item.id" style="margin-right: 6px; margin-bottom: 4px;">
							{{ item.name }}
						</el-tag>
					</div>
				</div>
			</el-form-item>
		</el-form>
		<template #footer>
			<div style="flex: auto" @keyup.enter="clickSubmit">
				<el-button @click="clickCancel">取消</el-button>
				<el-button type="primary" @click="clickSubmit(ruleFormRef)">提交</el-button>
			</div>
		</template>
	</el-drawer>

	<el-dialog v-model="openGroupSelectorDialog" title="选择对象分组" width="70%">
		<el-table ref="groupTableRef" :data="groupTableData" :border="true" row-key="id" style="width: 100%"
			@selection-change="handleGroupSelectionChange">
			<el-table-column type="selection" reserve-selection width="55" />
			<el-table-column label="分组标识" prop="identity" />
			<el-table-column label="分组名称" prop="name" />
			<el-table-column label="更新时间" prop="updateTimestamp" width="200">
				<template #default="scope">
					{{ new Date(scope.row.updateTimestamp).toLocaleString() }}
				</template>
			</el-table-column>
		</el-table>
		<div style="margin-top: 0.5rem; display: flex; justify-content: flex-end;">
			<el-pagination size="small" v-model:current-page="groupPagination.currentPage"
				v-model:page-size="groupPagination.pageSize" :page-sizes="groupPagination.pageSizes" :background="true"
				layout="total, sizes, prev, pager, next" :total="groupPagination.total"
				@size-change="handleGroupSizeChange" @current-change="handleGroupCurrentChange" />
		</div>
		<template #footer>
			<div style="display: flex; justify-content: flex-end; gap: 8px;">
				<el-button @click="openGroupSelectorDialog = false">取消</el-button>
				<el-button type="primary" @click="confirmGroupSelection">确认</el-button>
			</div>
		</template>
	</el-dialog>
</template>

<script lang="js" setup>
import { ref, reactive, onMounted, nextTick } from 'vue'
import { Target } from '@/scripts/target'
import { TargetGroup } from '@/scripts/target_group'
import { ElMessage, ElMessageBox } from 'element-plus'

const openEditWindow = ref(false), ruleFormRef = ref()
const openGroupSelectorDialog = ref(false)
const isEditMode = ref(false)
const editingObjId = ref('')
const groupTableRef = ref()
const target = reactive(new Target('', '', '', []))
const selectedGroups = ref([])
const groupTableData = ref([])
const selectedGroupMap = ref(new Map())
const groupPagination = reactive({
	currentPage: 1,
	pageSize: 10,
	pageSizes: [10, 20, 30, 50],
	total: 0,
})
const pagination = reactive({
	currentPage: 1,
	pageSize: 15,
	pageSizes: [15, 20, 30, 50],
	total: 0,
})
const tableData = ref([])

const rules = reactive({
	targetId: [
		{ required: true, message: '请输入对象标识', trigger: 'blur' },
		{ min: 3, max: 50, message: '长度请控制在 3-50', trigger: 'blur' },
	],
	targetName: [
		{ required: true, message: '请输入对象名称', trigger: 'blur' },
		{ min: 2, max: 100, message: '长度请控制在 2-100', trigger: 'blur' },
	],
	targetCategory: [
		{ required: true, message: '请选择对象类型', trigger: 'change' },
	],
	groups: [
		{
			required: true,
			validator: (_, value, callback) => {
				if (!value || value.length === 0) {
					callback(new Error('请至少选择一个分组'))
					return
				}
				callback()
			},
			trigger: 'change',
		},
	],
})

const resetTargetForm = () => {
	Object.assign(target, new Target('', '', '', []))
	selectedGroups.value = []
	selectedGroupMap.value = new Map()
	editingObjId.value = ''
	isEditMode.value = false
}

const openCreate = () => {
	resetTargetForm()
	openEditWindow.value = true
}

const handleEdit = (index, row) => {
	isEditMode.value = true
	editingObjId.value = row.id
	target.targetId = row.targetId || ''
	target.targetName = row.targetName || ''
	target.targetCategory = row.targetCategory || ''
	target.groups = (row.targetGroups || []).map((item) => ({
		id: item.id,
		identity: item.identity,
		name: item.name,
	}))
	selectedGroups.value = [...target.groups]
	selectedGroupMap.value = new Map(target.groups.map((item) => [item.id, item]))
	openEditWindow.value = true
}

const clickCancel = () => {
	resetTargetForm()
	openEditWindow.value = false
}

const clickSubmit = () => {
	ruleFormRef.value.validate((valid) => {
		if (valid) {
			const req = isEditMode.value ? target.update(editingObjId.value) : target.create()
			req.then(() => {
				ElMessage.success(isEditMode.value ? '更新成功' : '创建成功')
				clickCancel()
				queryTargets()
			})
		}
	})
}

const loadTargetGroupsForSelector = async () => {
	const res = await TargetGroup.queryByPage(groupPagination.currentPage, groupPagination.pageSize)
	const data = res.data
	groupTableData.value = data.lst || []
	groupPagination.total = data.total || 0
}

const syncGroupSelectionToTable = async () => {
	await nextTick()
	const table = groupTableRef.value
	if (!table) {
		return
	}
	table.clearSelection()
	const selectedIdSet = new Set((target.groups || []).map((item) => item.id))
	groupTableData.value.forEach((row) => {
		if (selectedIdSet.has(row.id)) {
			table.toggleRowSelection(row, true)
		}
	})
}

const openGroupSelector = async () => {
	selectedGroupMap.value = new Map((target.groups || []).map((item) => [item.id, item]))
	groupPagination.currentPage = 1
	await loadTargetGroupsForSelector()
	openGroupSelectorDialog.value = true
	await syncGroupSelectionToTable()
}

const handleGroupSelectionChange = (selection) => {
	const currentPageIdSet = new Set((groupTableData.value || []).map((item) => item.id))
	currentPageIdSet.forEach((id) => {
		selectedGroupMap.value.delete(id)
	})
	selection.forEach((item) => {
		selectedGroupMap.value.set(item.id, {
			id: item.id,
			identity: item.identity,
			name: item.name,
		})
	})
	selectedGroups.value = Array.from(selectedGroupMap.value.values())
}

const confirmGroupSelection = () => {
	target.groups = Array.from(selectedGroupMap.value.values())
	selectedGroups.value = [...target.groups]
	openGroupSelectorDialog.value = false
}

const handleGroupSizeChange = async (newSize) => {
	groupPagination.pageSize = newSize
	groupPagination.currentPage = 1
	await loadTargetGroupsForSelector()
	await syncGroupSelectionToTable()
}

const handleGroupCurrentChange = async (newPage) => {
	groupPagination.currentPage = newPage
	await loadTargetGroupsForSelector()
	await syncGroupSelectionToTable()
}

const queryTargets = () => {
	Target.queryByPage(pagination.currentPage, pagination.pageSize, true).then((res) => {
		const data = res.data
		tableData.value = data.lst || []
		pagination.total = data.total || 0
	})
}

const handleSizeChange = (newSize) => {
	pagination.pageSize = newSize
	queryTargets()
}

const handleCurrentChange = (newPage) => {
	pagination.currentPage = newPage
	queryTargets()
}

const handleDelete = (index, row) => {
	ElMessageBox.confirm(
		`是否确认删除该对象：${row.targetName}？`,
		'Warning',
		{
			confirmButtonText: '确认',
			cancelButtonText: '取消',
			type: 'warning',
		}
	).then(() => {
		Target.delete(row.id).then(() => {
			ElMessage.success('删除成功')
			queryTargets()
		})
	}).catch(() => {
		ElMessage({
			type: 'info',
			message: '删除取消',
		})
	})
}

onMounted(() => {
	queryTargets()
})
</script>

<style scoped lang="scss">
.op-bar {
	display: flex;
	justify-content: space-between;
}

.group-tags-cell {
	display: flex;
	flex-wrap: nowrap;
	gap: 6px;
	overflow: hidden;
	white-space: nowrap;
}

.group-tag-item {
	flex: 0 0 auto;
}
</style>