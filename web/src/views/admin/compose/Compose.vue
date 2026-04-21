<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="compose-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Compose 项目管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            创建项目
          </el-button>
        </div>
      </template>

      <div class="table-toolbar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索项目名称"
          clearable
          style="width: 300px"
          @clear="loadProjects"
          @keyup.enter="loadProjects"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="loadProjects">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table
        :data="filteredProjects"
        v-loading="loading"
        stripe
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="name" label="项目名称" min-width="200" />
        <el-table-column label="操作" width="400" fixed="right">
          <template #default="{ row }">
            <el-button
              type="success"
              size="small"
              @click="handleUp(row)"
              :loading="loadingMap[row.name]"
            >
              启动
            </el-button>
            <el-button
              type="warning"
              size="small"
              @click="handleStop(row)"
              :loading="loadingMap[row.name]"
            >
              停止
            </el-button>
            <el-button
              type="info"
              size="small"
              @click="handleRestart(row)"
              :loading="loadingMap[row.name]"
            >
              重启
            </el-button>
            <el-button
              type="primary"
              size="small"
              @click="handleLogs(row)"
            >
              日志
            </el-button>
            <el-button
              type="danger"
              size="small"
              @click="handleDown(row)"
              :loading="loadingMap[row.name]"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="创建 Compose 项目" width="500px">
      <el-form :model="createForm" label-width="120px">
        <el-form-item label="项目名称" required>
          <el-input v-model="createForm.name" placeholder="输入项目名称" />
        </el-form-item>
        <el-form-item label="配置文件目录">
          <el-input
            v-model="createForm.dir_path"
            placeholder="docker-compose.yml 所在目录"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">
          创建
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showLogsDialog" title="项目日志" width="800px">
      <div class="logs-container">
        <pre class="logs-content">{{ logs }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Search, Refresh } from "@element-plus/icons-vue";
import {
  getComposeProjectsAPI,
  createComposeAPI,
  upComposeAPI,
  downComposeAPI,
  startComposeAPI,
  stopComposeAPI,
  restartComposeAPI,
  getComposeLogsAPI,
} from "@/api/compose";

const loading = ref(false);
const projects = ref<string[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showCreateDialog = ref(false);
const creating = ref(false);
const createForm = ref({ name: "", dir_path: "" });

const showLogsDialog = ref(false);
const logs = ref("");
const currentProject = ref("");

const filteredProjects = computed(() => {
  if (!searchQuery.value) return projects.value;
  const query = searchQuery.value.toLowerCase();
  return projects.value.filter((p) => p.toLowerCase().includes(query));
});

const loadProjects = async () => {
  loading.value = true;
  try {
    const res = await getComposeProjectsAPI();
    projects.value = res.list || [];
  } catch {
    ElMessage.error("获取项目列表失败");
  } finally {
    loading.value = false;
  }
};

const handleCreate = async () => {
  if (!createForm.value.name) {
    ElMessage.warning("请输入项目名称");
    return;
  }
  creating.value = true;
  try {
    await createComposeAPI(createForm.value);
    ElMessage.success("项目创建成功");
    showCreateDialog.value = false;
    createForm.value = { name: "", dir_path: "" };
    await loadProjects();
  } catch {
    ElMessage.error("项目创建失败");
  } finally {
    creating.value = false;
  }
};

const handleUp = async (name: string) => {
  try {
    await ElMessageBox.confirm(`确定启动项目 "${name}" 吗?`, "提示");
    loadingMap.value[name] = true;
    await upComposeAPI({ name, yaml_path: "" });
    ElMessage.success("项目正在启动");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[name] = false;
  }
};

const handleStop = async (name: string) => {
  try {
    await ElMessageBox.confirm(`确定停止项目 "${name}" 吗?`, "提示");
    loadingMap.value[name] = true;
    await stopComposeAPI({ name });
    ElMessage.success("项目已停止");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[name] = false;
  }
};

const handleRestart = async (name: string) => {
  try {
    await ElMessageBox.confirm(`确定重启项目 "${name}" 吗?`, "提示");
    loadingMap.value[name] = true;
    await restartComposeAPI({ name });
    ElMessage.success("项目正在重启");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[name] = false;
  }
};

const handleDown = async (name: string) => {
  try {
    await ElMessageBox.confirm(
      `确定删除项目 "${name}" 吗? 这将停止并删除所有相关容器!`,
      "警告",
      { type: "warning" }
    );
    loadingMap.value[name] = true;
    await downComposeAPI({ name });
    ElMessage.success("项目已删除");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[name] = false;
  }
};

const handleLogs = async (name: string) => {
  currentProject.value = name;
  logs.value = "加载中...";
  showLogsDialog.value = true;
  try {
    const res = await getComposeLogsAPI({ name });
    logs.value = res.logs || "无日志内容";
  } catch {
    logs.value = "加载日志失败";
  }
};

onMounted(() => {
  loadProjects();
});
</script>

<style scoped lang="scss">
.compose-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.table-toolbar {
  display: flex;
  gap: 12px;
  align-items: center;
}

.logs-container {
  .logs-content {
    background: #1e1e1e;
    color: #d4d4d4;
    padding: 16px;
    border-radius: 4px;
    max-height: 500px;
    overflow-y: auto;
    font-family: "Courier New", monospace;
    font-size: 12px;
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-all;
  }
}
</style>