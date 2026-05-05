<template>
  <div class="ticket-list-container">
    <div class="toolbar">
      <el-form :inline="true" class="filter-form">
        <el-form-item label="标题">
          <el-input v-model="searchTitle" placeholder="按标题搜索..." clearable></el-input>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filterStatus" placeholder="全部状态" clearable style="width: 150px;">
            <el-option label="全部状态" value=""></el-option>
            <el-option label="待处理" value="0"></el-option>
            <el-option label="处理中" value="1"></el-option>
            <el-option label="已完成" value="2"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="createDialogVisible = true">创建工单</el-button>
        </el-form-item>
      </el-form>
    </div>

    <el-table :data="filteredTickets" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="80" align="center"></el-table-column>
      <el-table-column prop="title" label="标题" show-overflow-tooltip></el-table-column>
      <el-table-column prop="severity" label="紧急程度" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="getSeverityType(row.severity)">P{{ row.severity }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="120" align="center">
        <template #default="{ row }">
          <el-tag :type="getStatusType(row.status)">{{ getStatusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="creator" label="创建人" width="120" align="center"></el-table-column>
      <el-table-column prop="handler" label="处理人" width="120" align="center">
        <template #default="{ row }">
          {{ row.handler || '-' }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" align="center" v-if="currentRole === 'Admin'">
        <template #default="{ row }">
          <el-button 
            v-if="row.status === 0" 
            size="small" 
            type="primary" 
            @click="updateStatus(row.id, 1)">
            Take
          </el-button>
          <el-button 
            v-else-if="row.status === 1" 
            size="small" 
            type="success" 
            @click="updateStatus(row.id, 2)">
            Complete
          </el-button>
          <span v-else class="text-muted" style="margin-right: 8px;">已结束</span>
          <!-- 删除工单按钮 (Admin 特权) -->
          <el-button 
            size="small" 
            type="danger" 
            @click="deleteTicket(row.id)">
            Delete
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Create Ticket Dialog -->
    <el-dialog v-model="createDialogVisible" title="新建工单" width="500px">
      <el-form :model="newTicket" label-width="100px" ref="formRef">
        <el-form-item label="标题" required>
          <el-input v-model="newTicket.title" placeholder="简述遇到的问题"></el-input>
        </el-form-item>
        <el-form-item label="问题描述" required>
          <el-input type="textarea" v-model="newTicket.description" :rows="4" placeholder="详细的问题或需求"></el-input>
        </el-form-item>
        <el-form-item label="紧急程度" required>
          <el-select v-model="newTicket.severity" placeholder="请选择紧急程度">
            <el-option label="P0" :value="0"></el-option>
            <el-option label="P1" :value="1"></el-option>
            <el-option label="P2" :value="2"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="createDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitTicket" :loading="submitting">提交</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import request from '../api/request';

const currentRole = ref(localStorage.getItem('currentRole') || 'Employee');

const tickets = ref([]);
const loading = ref(false);

const searchTitle = ref('');
const filterStatus = ref('');

const createDialogVisible = ref(false);
const submitting = ref(false);
const newTicket = ref({ title: '', description: '', severity: 2 });

const filteredTickets = computed(() => {
  return tickets.value.filter(ticket => {
    const matchTitle = !searchTitle.value || ticket.title.toLowerCase().includes(searchTitle.value.toLowerCase());
    const matchStatus = filterStatus.value === null || filterStatus.value === '' || String(ticket.status) === filterStatus.value;
    return matchTitle && matchStatus;
  });
});

const getStatusLabel = (status) => {
  const map = { 0: '待处理', 1: '处理中', 2: '已完成' };
  return map[status] || '未知';
}

const getStatusType = (status) => {
  const map = { 0: 'info', 1: 'warning', 2: 'success' };
  return map[status] || 'info';
}

const getSeverityType = (sever) => {
  const map = { 0: 'danger', 1: 'warning', 2: 'info' };
  return map[sever] || 'info';
}

/**
 * 核心交互：通过 GET 接口远程拉取工单列表，支持根据登录态自适应展示
 * - Employee：接口底层自动拦截数据只返回自身的 Ticket。
 * - Admin：接口返回全量 Ticket。
 *
 * @async
 * @function fetchTickets
 * @returns {Promise<void>} 成功更新组件内 ref 的 tickets；出现异常调用 Element Plus 反馈错误信息。
 */
const fetchTickets = async () => {
  loading.value = true;
  try {
    const res = await request.get('');
    if (res.code === 0) tickets.value = res.data;
    else ElMessage.error(res.msg);
  } catch (error) {
    ElMessage.error('工单列表获取失败');
  } finally {
    loading.value = false;
  }
};

/**
 * 删除工单 (Admin 专用)
 * - 只有拥有 Admin 角色的请求由后端校验通过并真实删除数据
 *
 * @async
 * @function deleteTicket
 * @param {number} id - 操作流转的特定工单 ID
 * @returns {Promise<void>}
 */
const deleteTicket = async (id) => {
  try {
    const res = await request.delete(`/${id}`);
    if (res.code === 0) {
      ElMessage.success('工单已删除');
      fetchTickets();
    } else {
      ElMessage.error(res.msg);
    }
  } catch (error) {
    ElMessage.error(error.response?.data?.msg || '删除过程出错');
  }
};

/**
 * 核心逻辑：发起 SRE 工单状态单向流转请求 (Admin 专用操作)
 * - 当 Status=0（待处理）传入新状态为 1（接单）。
 * - 当 Status=1（处理中）传入新状态为 2（结单）。
 * 后端实施拦截。
 *
 * @async
 * @function updateStatus
 * @param {number} id - 操作流转的特定工单 ID
 * @param {number} newStatus - 意欲变更为的下一个状态值 (强校验 0->1->2 顺序)
 * @returns {Promise<void>} 后端修改失败或回绝（例如400越级请求），由 catch 进行捕获渲染并提示，更新成功则重新拉取列表以渲染最新的 UI。
 */
const updateStatus = async (id, newStatus) => {
  try {
    const res = await request.put(`/${id}/status`, { status: newStatus });
    if (res.code === 0) {
      ElMessage.success('状态流转成功');
      fetchTickets();
    } else {
      ElMessage.error(res.msg);
    }
  } catch (error) {
    ElMessage.error(error.response?.data?.msg || '操作失败');
  }
};

/**
 * 核心操作：员工提交创建新的故障/请求工单
 * 读取表单上双向绑定的描述信息发起 POST。
 *
 * @async
 * @function submitTicket
 * @returns {Promise<void>} 若前端必填校验失败则直接弹窗返回；接口创建成功将重置表单、关闭 Dialog 会话并拉取最新列表
 */
const submitTicket = async () => {
  if (!newTicket.value.title || newTicket.value.severity === '') {
    ElMessage.warning('标题与紧急程度为必填项');
    return;
  }
  submitting.value = true;
  try {
    const res = await request.post('', newTicket.value);
    if (res.code === 0) {
      ElMessage.success('工单创建成功');
      createDialogVisible.value = false;
      newTicket.value = { title: '', description: '', severity: 2 };
      fetchTickets();
    } else {
      ElMessage.error(res.msg);
    }
  } catch (error) {
    ElMessage.error('创建工单失败');
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchTickets();
});
</script>

<style scoped>
.ticket-list-container {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.05);
}

.toolbar {
  margin-bottom: 20px;
  display: flex;
  justify-content: center;
}

.filter-form {
  display: flex;
  justify-content: center;
}

.text-muted {
  color: #909399;
  font-size: 13px;
}
</style>
