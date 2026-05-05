<template>
  <el-container class="app-container">
    <el-header class="app-header">
      <div class="logo">
        <el-icon><Monitor /></el-icon>
        <span class="title">运维工单系统</span>
      </div>
      
      <div class="nav-links">
        <el-menu mode="horizontal" :default-active="$route.path" router :ellipsis="false">
          <el-menu-item index="/">工单列表</el-menu-item>
          <el-menu-item index="/dashboard">仪表盘</el-menu-item>
        </el-menu>
      </div>

      <div class="user-actions">
        <div class="current-user">
          <el-tag size="small" type="info">{{ currentUser }}</el-tag>
        </div>
        <el-dropdown @command="handleRoleSwitch">
          <span class="el-dropdown-link">
            {{ currentRole === 'Admin' ? '运维 (Admin)' : '员工 (Employee)' }}<el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="Employee">👩‍💻 员工 (Alice)</el-dropdown-item>
              <el-dropdown-item command="Admin">👨‍🔧 运维 (Bob)</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </el-header>

    <el-main class="app-main">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { ArrowDown, Monitor } from '@element-plus/icons-vue';

// Initialize defaults if none configured
onMounted(() => {
  if (!localStorage.getItem('currentRole') || !localStorage.getItem('currentUser')) {
    localStorage.setItem('currentRole', 'Employee');
    localStorage.setItem('currentUser', 'Alice');
  }
});

const currentRole = ref(localStorage.getItem('currentRole') || 'Employee');
const currentUser = ref(localStorage.getItem('currentUser') || 'Alice');

/**
 * 切换全局用户角色的核心交互函数
 * 以硬编码方式模拟真实系统中不同权限账户的登录态 (Admin=Bob, Employee=Alice)
 *
 * @param {string} role - 目标角色标记，"Admin" 或 "Employee"
 * @returns {void} 在 localStorage 中修改并强制重新加载浏览器，触发新的请求拦截器加载对应身份
 */
const handleRoleSwitch = (role) => {
  const user = role === 'Admin' ? 'Bob' : 'Alice';
  localStorage.setItem('currentRole', role);
  localStorage.setItem('currentUser', user);
  // Reload page to re-fetch component data with new authentication headers
  window.location.reload();
};
</script>

<style scoped>
.app-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--el-border-color-light);
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  background-color: #fff;
  padding: 0 20px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 18px;
  font-weight: bold;
  color: var(--el-color-primary);
  margin-right: 30px;
}

.nav-links {
  flex: 1;
}
.app-header .el-menu {
  border-bottom: none;
}

.user-actions {
  display: flex;
  align-items: center;
  gap: 15px;
}

.el-dropdown-link {
  cursor: pointer;
  color: var(--el-color-primary);
  display: flex;
  align-items: center;
  font-weight: bold;
}

.app-main {
  background-color: #f5f7fa;
  flex: 1;
  padding: 20px;
  overflow-y: auto;
}
</style>
