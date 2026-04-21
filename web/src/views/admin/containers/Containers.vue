<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="containers-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>容器管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            创建容器
          </el-button>
        </div>
      </template>

      <div class="table-toolbar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索容器名称或镜像"
          clearable
          style="width: 300px"
          @clear="loadContainers"
          @keyup.enter="loadContainers"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="loadContainers">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table
        :data="filteredContainers"
        v-loading="loading"
        stripe
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="name" label="容器名称" min-width="150" />
        <el-table-column prop="image" label="镜像" min-width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="ports" label="端口映射" min-width="150" show-overflow-tooltip />
        <el-table-column prop="command" label="命令" min-width="200" show-overflow-tooltip />
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'running'"
              type="success"
              size="small"
              @click="handleStart(row)"
              :loading="row.loading"
            >
              启动
            </el-button>
            <el-button
              v-else
              type="warning"
              size="small"
              @click="handleStop(row)"
              :loading="row.loading"
            >
              停止
            </el-button>
            <el-button
              type="info"
              size="small"
              @click="handleRestart(row)"
              :loading="row.loading"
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
              @click="handleRemove(row)"
              :loading="row.loading"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="创建容器" width="600px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="镜像" required>
          <el-input v-model="createForm.image" placeholder="例如: nginx:latest" />
        </el-form-item>
        <el-form-item label="容器名称">
          <el-input v-model="createForm.name" placeholder="可选，不填则自动生成" />
        </el-form-item>
        <el-form-item label="端口映射">
          <div class="port-mappings">
            <div v-for="(port, index) in createForm.ports" :key="index" class="port-row">
              <el-input-number v-model="port.host_port" :min="1" :max="65535" placeholder="主机端口" />
              <span class="port-separator">:</span>
              <el-input-number v-model="port.container_port" :min="1" :max="65535" placeholder="容器端口" />
              <el-select v-model="port.protocol" style="width: 80px">
                <el-option label="TCP" value="tcp" />
                <el-option label="UDP" value="udp" />
              </el-select>
              <el-button @click="removePort(index)" :icon="Delete" circle />
            </div>
            <el-button @click="addPort" type="primary" plain>
              <el-icon><Plus /></el-icon>
              添加端口
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="环境变量">
          <div class="env-list">
            <div v-for="(env, index) in (createForm.env || [])" :key="index" class="env-row">
              <el-input v-model="createForm.env![index]" placeholder="KEY=VALUE" />
              <el-button @click="removeEnv(index)" :icon="Delete" circle />
            </div>
            <el-button @click="addEnv" type="primary" plain>
              <el-icon><Plus /></el-icon>
              添加环境变量
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="工作目录">
          <el-input v-model="createForm.dir" placeholder="例如: /app" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showLogsDialog" title="容器日志" width="800px">
      <div class="logs-container">
        <div class="logs-toolbar">
          <el-input-number v-model="logsTail" :min="10" :max="1000" :step="10" placeholder="日志行数" />
          <el-button @click="loadLogs">刷新</el-button>
        </div>
        <pre class="logs-content">{{ logs }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Delete, Search, Refresh } from "@element-plus/icons-vue";
import {
  getContainersAPI,
  createContainerAPI,
  startContainerAPI,
  stopContainerAPI,
  restartContainerAPI,
  removeContainerAPI,
  getContainerLogsAPI,
} from "@/api/containers";
import type { ContainerItem, CreateContainerReq } from "@/types/container";

const loading = ref(false);
const containers = ref<ContainerItem[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showCreateDialog = ref(false);
const creating = ref(false);
const createForm = ref<CreateContainerReq>({
  image: "",
  name: "",
  ports: [],
  env: [],
  dir: "",
});

const showLogsDialog = ref(false);
const logs = ref("");
const logsTail = ref(100);
const currentContainerId = ref("");

const filteredContainers = computed(() => {
  if (!searchQuery.value) return containers.value;
  const query = searchQuery.value.toLowerCase();
  return containers.value.filter(
    (c) =>
      c.name.toLowerCase().includes(query) ||
      c.image.toLowerCase().includes(query)
  );
});

const getStatusType = (status: string) => {
  const s = status.toLowerCase();
  if (s.includes("up") || s.includes("running")) return "success";
  if (s.includes("exited") || s.includes("stopped")) return "info";
  if (s.includes("paused")) return "warning";
  if (s.includes("restarting")) return "warning";
  if (s.includes("dead")) return "danger";
  return "info";
};

const loadContainers = async () => {
  loading.value = true;
  try {
    const res = await getContainersAPI();
    containers.value = res.list || [];
  } catch {
    ElMessage.error("获取容器列表失败");
  } finally {
    loading.value = false;
  }
};

const addPort = () => {
  createForm.value.ports?.push({ host_port: 0, container_port: 0, protocol: "tcp" });
};

const removePort = (index: number) => {
  createForm.value.ports?.splice(index, 1);
};

const addEnv = () => {
  if (!createForm.value.env) createForm.value.env = [];
  createForm.value.env.push("");
};

const removeEnv = (index: number) => {
  createForm.value.env?.splice(index, 1);
};

const handleCreate = async () => {
  if (!createForm.value.image) {
    ElMessage.warning("请输入镜像名称");
    return;
  }
  creating.value = true;
  try {
    const data: CreateContainerReq = { ...createForm.value };
    if (data.ports) {
      data.ports = data.ports.filter((p) => p.host_port > 0 && p.container_port > 0);
    }
    if (data.env) {
      data.env = data.env.filter((e) => e.trim());
    }
    await createContainerAPI(data);
    ElMessage.success("容器创建成功");
    showCreateDialog.value = false;
    createForm.value = { image: "", name: "", ports: [], env: [], dir: "" };
    await loadContainers();
  } catch {
    ElMessage.error("创建容器失败");
  } finally {
    creating.value = false;
  }
};

const handleStart = async (row: ContainerItem) => {
  try {
    await ElMessageBox.confirm(`确定启动容器 "${row.name}" 吗?`, "提示");
    loadingMap.value[row.id] = true;
    await startContainerAPI({ id: row.id });
    ElMessage.success("容器已启动");
    await loadContainers();
  } catch {
  } finally {
    loadingMap.value[row.id] = false;
  }
};

const handleStop = async (row: ContainerItem) => {
  try {
    await ElMessageBox.confirm(`确定停止容器 "${row.name}" 吗?`, "提示");
    loadingMap.value[row.id] = true;
    await stopContainerAPI({ id: row.id });
    ElMessage.success("容器已停止");
    await loadContainers();
  } catch {
  } finally {
    loadingMap.value[row.id] = false;
  }
};

const handleRestart = async (row: ContainerItem) => {
  try {
    await ElMessageBox.confirm(`确定重启容器 "${row.name}" 吗?`, "提示");
    loadingMap.value[row.id] = true;
    await restartContainerAPI({ id: row.id });
    ElMessage.success("容器正在重启");
    await loadContainers();
  } catch {
  } finally {
    loadingMap.value[row.id] = false;
  }
};

const handleRemove = async (row: ContainerItem) => {
  try {
    await ElMessageBox.confirm(
      `确定删除容器 "${row.name}" 吗? 此操作不可恢复!`,
      "警告",
      { type: "warning" }
    );
    loadingMap.value[row.id] = true;
    await removeContainerAPI({ id: row.id });
    ElMessage.success("容器已删除");
    await loadContainers();
  } catch {
  } finally {
    loadingMap.value[row.id] = false;
  }
};

const handleLogs = (row: ContainerItem) => {
  currentContainerId.value = row.id;
  logs.value = "";
  showLogsDialog.value = true;
  loadLogs();
};

const loadLogs = async () => {
  if (!currentContainerId.value) return;
  try {
    const res = await getContainerLogsAPI({
      id: currentContainerId.value,
      tail: String(logsTail.value),
    });
    logs.value = res.logs || "无日志内容";
  } catch {
    logs.value = "加载日志失败";
  }
};

onMounted(() => {
  loadContainers();
});
</script>

<style scoped lang="scss">
.containers-page {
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

.port-mappings,
.env-list {
  width: 100%;
}

.port-row,
.env-row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 8px;
}

.port-separator {
  color: #909399;
}

.logs-container {
  .logs-toolbar {
    display: flex;
    gap: 12px;
    margin-bottom: 12px;
  }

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