<template>
  <div class="dashboard-container">
    <h2 class="page-title">研发运维大盘</h2>
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-title">总工单量</div>
          <div class="stat-value">{{ stats.total }}</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card warning-card">
          <div class="stat-title">待处理</div>
          <div class="stat-value">{{ stats.pending }}</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card success-card">
          <div class="stat-title">已完成</div>
          <div class="stat-value">{{ stats.completed }}</div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import request from '../api/request';

const stats = ref({
  total: 0,
  pending: 0,
  completed: 0,
  processing: 0
});

/**
 * 仪表盘核心交互：获取基于当前身份所汇总的工作报表。
 * 若运维访问则返回系统全局处理汇总。若普通员工访问则只返回自己提交工单的进展情况。
 * 
 * @async
 * @function fetchStats
 * @returns {Promise<void>} 成功更新组件用于渲染仪表卡片数字的 {total, pending, processing, completed} 对象；失败通过 Element Plus 吐出提示。
 */
const fetchStats = async () => {
  try {
    const res = await request.get('/dashboard');
    if (res.code === 0) {
      stats.value = res.data;
    } else {
      ElMessage.error(res.msg);
    }
  } catch (error) {
    ElMessage.error('加载仪表盘数据失败');
  }
};

onMounted(() => {
  fetchStats();
});
</script>

<style scoped>
.dashboard-container {
  padding: 20px;
}

.page-title {
  margin-top: 0;
  margin-bottom: 24px;
  color: #303133;
  text-align: center;
}

.stat-card {
  text-align: center;
  padding: 20px 0;
}

.stat-title {
  font-size: 16px;
  color: #909399;
  margin-bottom: 10px;
}

.stat-value {
  font-size: 36px;
  font-weight: bold;
  color: #409EFF;
}

.warning-card .stat-value {
  color: #E6A23C;
}

.success-card .stat-value {
  color: #67C23A;
}
</style>
