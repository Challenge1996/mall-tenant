<template>
  <div class="tenant-container">
    <el-card class="search-card">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="店铺名称">
          <el-input v-model="searchForm.shopName" placeholder="请输入店铺名称" clearable />
        </el-form-item>
        <el-form-item label="联系电话">
          <el-input v-model="searchForm.contactPhone" placeholder="请输入联系电话" clearable />
        </el-form-item>
        <el-form-item label="店铺状态">
          <el-select v-model="searchForm.shopStatus" placeholder="请选择状态" clearable>
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="handleReset">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>商户列表</span>
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            新增商户
          </el-button>
        </div>
      </template>

      <el-table :data="tableData" v-loading="loading" stripe>
        <el-table-column prop="tenantId" label="商户ID" width="150" />
        <el-table-column prop="shopName" label="店铺名称" min-width="150" />
        <el-table-column prop="shopStatus" label="店铺状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.shopStatus === 1 ? 'success' : 'danger'">
              {{ scope.row.shopStatus === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="validFrom" label="有效期开始" width="120" />
        <el-table-column prop="validTo" label="有效期结束" width="120" />
        <el-table-column prop="contactName" label="联系人" width="100" />
        <el-table-column prop="contactPhone" label="联系电话" width="130" />
        <el-table-column prop="contactEmail" label="邮箱" min-width="150" />
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="handleView(scope.row)">
              <el-icon><View /></el-icon>
              查看
            </el-button>
            <el-button type="primary" link @click="handleEdit(scope.row)">
              <el-icon><Edit /></el-icon>
              编辑
            </el-button>
            <el-button 
              :type="scope.row.shopStatus === 1 ? 'warning' : 'success'" 
              link 
              @click="handleToggleStatus(scope.row)"
            >
              <el-icon v-if="scope.row.shopStatus === 1"><Close /></el-icon>
              <el-icon v-else><Check /></el-icon>
              {{ scope.row.shopStatus === 1 ? '禁用' : '启用' }}
            </el-button>
            <el-button type="danger" link @click="handleDelete(scope.row)">
              <el-icon><Delete /></el-icon>
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
        class="pagination"
      />
    </el-card>

    <el-dialog 
      :title="dialogTitle" 
      v-model="dialogVisible" 
      width="700px"
      :close-on-click-modal="false"
    >
      <el-form 
        :model="tenantForm" 
        :rules="tenantRules" 
        ref="tenantFormRef" 
        label-width="120px"
      >
        <el-form-item label="商户ID" v-if="isView">
          <el-input v-model="tenantForm.tenantId" disabled />
        </el-form-item>
        <el-form-item label="店铺名称" prop="shopName">
          <el-input 
            v-model="tenantForm.shopName" 
            placeholder="请输入店铺名称" 
            :disabled="isView"
          />
        </el-form-item>
        <el-form-item label="店铺状态" v-if="!isAdd">
          <el-tag :type="tenantForm.shopStatus === 1 ? 'success' : 'danger'">
            {{ tenantForm.shopStatus === 1 ? '启用' : '禁用' }}
          </el-tag>
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="有效期开始" prop="validFrom">
              <el-date-picker
                v-model="tenantForm.validFrom"
                type="date"
                placeholder="选择开始日期"
                value-format="YYYY-MM-DD"
                :disabled="isView"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="有效期结束" prop="validTo">
              <el-date-picker
                v-model="tenantForm.validTo"
                type="date"
                placeholder="选择结束日期"
                value-format="YYYY-MM-DD"
                :disabled="isView"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="联系人" prop="contactName">
              <el-input 
                v-model="tenantForm.contactName" 
                placeholder="请输入联系人姓名" 
                :disabled="isView"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话" prop="contactPhone">
              <el-input 
                v-model="tenantForm.contactPhone" 
                placeholder="请输入联系电话" 
                :disabled="isView"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="联系邮箱" prop="contactEmail">
          <el-input 
            v-model="tenantForm.contactEmail" 
            placeholder="请输入联系邮箱" 
            :disabled="isView"
          />
        </el-form-item>
        <el-form-item label="店铺地址">
          <el-input 
            v-model="tenantForm.shopAddress" 
            placeholder="请输入店铺地址" 
            :disabled="isView"
            type="textarea"
            :rows="2"
          />
        </el-form-item>
        <el-form-item label="营业执照编号">
          <el-input 
            v-model="tenantForm.businessLicense" 
            placeholder="请输入营业执照编号" 
            :disabled="isView"
          />
        </el-form-item>
        <el-form-item label="店铺Logo">
          <el-input 
            v-model="tenantForm.shopLogo" 
            placeholder="请输入店铺Logo URL" 
            :disabled="isView"
          />
        </el-form-item>
        <el-form-item label="店铺描述">
          <el-input 
            v-model="tenantForm.description" 
            placeholder="请输入店铺描述" 
            :disabled="isView"
            type="textarea"
            :rows="3"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button 
            type="primary" 
            @click="handleSubmit" 
            v-if="!isView"
            :loading="submitLoading"
          >
            确定
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Search,
  Refresh,
  Plus,
  View,
  Edit,
  Close,
  Check,
  Delete
} from '@element-plus/icons-vue'
import { 
  createTenant, 
  updateTenant, 
  getTenantList, 
  getTenantDetail, 
  updateTenantStatus, 
  deleteTenant 
} from '@/api/tenant'

const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const dialogTitle = ref('')
const isAdd = ref(false)
const isView = ref(false)
const tenantFormRef = ref(null)

const searchForm = reactive({
  shopName: '',
  contactPhone: '',
  shopStatus: null
})

const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

const tableData = ref([])

const tenantForm = reactive({
  id: null,
  tenantId: '',
  shopName: '',
  shopStatus: 1,
  validFrom: '',
  validTo: '',
  contactName: '',
  contactPhone: '',
  contactEmail: '',
  shopAddress: '',
  businessLicense: '',
  shopLogo: '',
  description: ''
})

const tenantRules = {
  shopName: [
    { required: true, message: '请输入店铺名称', trigger: 'blur' }
  ],
  validFrom: [
    { required: true, message: '请选择有效期开始日期', trigger: 'change' }
  ],
  validTo: [
    { required: true, message: '请选择有效期结束日期', trigger: 'change' }
  ],
  contactName: [
    { required: true, message: '请输入联系人姓名', trigger: 'blur' }
  ],
  contactPhone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' }
  ],
  contactEmail: [
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ]
}

const fetchTenantList = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize,
      ...searchForm
    }
    if (params.shopStatus === null) {
      delete params.shopStatus
    }
    if (params.shopName === '') {
      delete params.shopName
    }
    if (params.contactPhone === '') {
      delete params.contactPhone
    }
    const res = await getTenantList(params)
    tableData.value = res.data.list
    pagination.total = res.data.total
  } catch (error) {
    console.error('获取商户列表失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.page = 1
  fetchTenantList()
}

const handleReset = () => {
  searchForm.shopName = ''
  searchForm.contactPhone = ''
  searchForm.shopStatus = null
  pagination.page = 1
  fetchTenantList()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  fetchTenantList()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchTenantList()
}

const resetTenantForm = () => {
  tenantForm.id = null
  tenantForm.tenantId = ''
  tenantForm.shopName = ''
  tenantForm.shopStatus = 1
  tenantForm.validFrom = ''
  tenantForm.validTo = ''
  tenantForm.contactName = ''
  tenantForm.contactPhone = ''
  tenantForm.contactEmail = ''
  tenantForm.shopAddress = ''
  tenantForm.businessLicense = ''
  tenantForm.shopLogo = ''
  tenantForm.description = ''
}

const handleAdd = () => {
  resetTenantForm()
  isAdd.value = true
  isView.value = false
  dialogTitle.value = '新增商户'
  dialogVisible.value = true
}

const handleView = async (row) => {
  try {
    const res = await getTenantDetail(row.id)
    Object.assign(tenantForm, res.data)
    isAdd.value = false
    isView.value = true
    dialogTitle.value = '查看商户'
    dialogVisible.value = true
  } catch (error) {
    console.error('获取商户详情失败:', error)
  }
}

const handleEdit = async (row) => {
  try {
    const res = await getTenantDetail(row.id)
    Object.assign(tenantForm, res.data)
    isAdd.value = false
    isView.value = false
    dialogTitle.value = '编辑商户'
    dialogVisible.value = true
  } catch (error) {
    console.error('获取商户详情失败:', error)
  }
}

const handleToggleStatus = async (row) => {
  const action = row.shopStatus === 1 ? '禁用' : '启用'
  try {
    await ElMessageBox.confirm(
      `确定要${action}该商户吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    await updateTenantStatus({
      id: row.id,
      shopStatus: row.shopStatus === 1 ? 0 : 1
    })
    ElMessage.success(`${action}成功`)
    fetchTenantList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error(`${action}商户失败:`, error)
    }
  }
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      '确定要删除该商户吗？删除后无法恢复！',
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    await deleteTenant(row.id)
    ElMessage.success('删除成功')
    fetchTenantList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除商户失败:', error)
    }
  }
}

const handleSubmit = async () => {
  if (!tenantFormRef.value) return
  
  await tenantFormRef.value.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        if (isAdd.value) {
          await createTenant({
            shopName: tenantForm.shopName,
            validFrom: tenantForm.validFrom,
            validTo: tenantForm.validTo,
            contactName: tenantForm.contactName,
            contactPhone: tenantForm.contactPhone,
            contactEmail: tenantForm.contactEmail,
            shopAddress: tenantForm.shopAddress,
            businessLicense: tenantForm.businessLicense,
            shopLogo: tenantForm.shopLogo,
            description: tenantForm.description
          })
          ElMessage.success('创建成功')
        } else {
          await updateTenant({
            id: tenantForm.id,
            shopName: tenantForm.shopName,
            validFrom: tenantForm.validFrom,
            validTo: tenantForm.validTo,
            contactName: tenantForm.contactName,
            contactPhone: tenantForm.contactPhone,
            contactEmail: tenantForm.contactEmail,
            shopAddress: tenantForm.shopAddress,
            businessLicense: tenantForm.businessLicense,
            shopLogo: tenantForm.shopLogo,
            description: tenantForm.description
          })
          ElMessage.success('更新成功')
        }
        dialogVisible.value = false
        fetchTenantList()
      } catch (error) {
        console.error('提交失败:', error)
      } finally {
        submitLoading.value = false
      }
    }
  })
}

onMounted(() => {
  fetchTenantList()
})
</script>

<style lang="scss" scoped>
.tenant-container {
  .search-card {
    margin-bottom: 20px;
    
    .search-form {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
    }
  }
  
  .table-card {
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    
    .pagination {
      margin-top: 20px;
      display: flex;
      justify-content: flex-end;
    }
  }
}
</style>
