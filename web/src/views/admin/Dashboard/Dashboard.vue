<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="dashboard-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Docker 服务状态</span>
          <el-button @click="loadStatus" :loading="loadingStatus">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>
      <div class="status-content">
        <div class="status-item">
          <span class="status-label">服务状态:</span>
          <el-tag :type="dockerStatus === 'running' ? 'success' : 'danger'" size="large">
            {{ dockerStatus || '未知' }}
          </el-tag>
        </div>
        <div class="status-actions">
          <el-button type="success" @click="handleStart" :loading="actionLoading">
            启动
          </el-button>
          <el-button type="warning" @click="handleStop" :loading="actionLoading">
            停止
          </el-button>
          <el-button type="info" @click="handleRestart" :loading="actionLoading">
            重启
          </el-button>
        </div>
      </div>
    </el-card>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon containers-icon">
              <el-icon><Box /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.containers }}</div>
              <div class="stat-label">容器数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon images-icon">
              <el-icon><Picture /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.images }}</div>
              <div class="stat-label">镜像数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon volumes-icon">
              <el-icon><FolderOpened /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.volumes }}</div>
              <div class="stat-label">卷数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon networks-icon">
              <el-icon><Connection /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.networks }}</div>
              <div class="stat-label">网络数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :md="12">
        <el-card>
          <template #header>
            <span>系统信息</span>
          </template>
          <div v-loading="loadingInfo">
            <div class="info-grid" v-if="systemInfo">
              <div class="info-item">
                <span class="info-label">Docker 版本</span>
                <span class="info-value">{{ systemInfo.server_version }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">操作系统</span>
                <span class="info-value">{{ systemInfo.os }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">架构</span>
                <span class="info-value">{{ systemInfo.architecture }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">CPU 核心数</span>
                <span class="info-value">{{ systemInfo.cpus }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">总内存</span>
                <span class="info-value">{{ formatMemory(systemInfo.total_memory) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">Docker 根目录</span>
                <span class="info-value">{{ systemInfo.docker_root_dir }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :md="12">
        <el-card>
          <template #header>
            <span>磁盘使用情况</span>
          </template>
          <div v-loading="loadingDisk">
            <div class="disk-grid" v-if="diskUsage">
              <div class="disk-item">
                <div class="disk-label">层大小</div>
                <div class="disk-value">{{ formatBytes(diskUsage.layers_size) }}</div>
              </div>
              <div class="disk-item">
                <div class="disk-label">容器数</div>
                <div class="disk-value">{{ diskUsage.containers }}</div>
              </div>
              <div class="disk-item">
                <div class="disk-label">镜像数</div>
                <div class="disk-value">{{ diskUsage.images }}</div>
              </div>
              <div class="disk-item">
                <div class="disk-label">卷数</div>
                <div class="disk-value">{{ diskUsage.volumes }}</div>
              </div>
              <div class="disk-item">
                <div class="disk-label">构建缓存</div>
                <div class="disk-value">{{ diskUsage.build_cache }}</div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card style="margin-top: 20px">
      <template #header>
        <span>版本信息</span>
      </template>
      <div v-loading="loadingVersion">
        <div class="version-grid" v-if="versionInfo">
          <div class="info-item">
            <span class="info-label">版本</span>
            <span class="info-value">{{ versionInfo.version }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">API 版本</span>
            <span class="info-value">{{ versionInfo.api_version }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">最低 API 版本</span>
            <span class="info-value">{{ versionInfo.min_api_version }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">操作系统</span>
            <span class="info-value">{{ versionInfo.os }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">架构</span>
            <span class="info-value">{{ versionInfo.arch }}</span>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage } from "element-plus";
import { Refresh, Box, Picture, FolderOpened, Connection } from "@element-plus/icons-vue";
import {
  getDockerServiceStatusAPI,
  startDockerServiceAPI,
  stopDockerServiceAPI,
  restartDockerServiceAPI,
  getSystemInfoAPI,
  getDiskUsageAPI,
  getVersionAPI,
} from "@/api/system";

const stats = ref({
  containers: 0,
  images: 0,
  volumes: 0,
  networks: 0,
});

const loadingStatus = ref(false);
const dockerStatus = ref("");
const actionLoading = ref(false);

const loadingInfo = ref(false);
const systemInfo = ref<{
  server_version: string;
  os: string;
  architecture: string;
  cpus: number;
  total_memory: number;
  docker_root_dir: string;
} | null>(null);

const loadingDisk = ref(false);
const diskUsage = ref<{
  layers_size: number;
  containers: number;
  images: number;
  volumes: number;
  build_cache: number;
} | null>(null);

const loadingVersion = ref(false);
const versionInfo = ref<{
  version: string;
  api_version: string;
  min_api_version: string;
  os: string;
  arch: string;
} | null>(null);

const formatMemory = (bytes: number) => {
  if (!bytes) return "未知";
  const gb = bytes / (1024 * 1024 * 1024);
  return `${gb.toFixed(2)} GB`;
};

const formatBytes = (bytes: number) => {
  if (!bytes) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let unitIndex = 0;
  let size = bytes;
  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }
  return `${size.toFixed(2)} ${units[unitIndex]}`;
};

const loadStatus = async () => {
  loadingStatus.value = true;
  try {
    const res = await getDockerServiceStatusAPI();
    dockerStatus.value = res.status;
  } catch {
    dockerStatus.value = "离线";
  } finally {
    loadingStatus.value = false;
  }
};

const handleStart = async () => {
  actionLoading.value = true;
  try {
    await startDockerServiceAPI();
    ElMessage.success("Docker 服务正在启动");
    await loadStatus();
  } catch {
    ElMessage.error("启动失败");
  } finally {
    actionLoading.value = false;
  }
};

const handleStop = async () => {
  actionLoading.value = true;
  try {
    await stopDockerServiceAPI();
    ElMessage.success("Docker 服务正在停止");
    await loadStatus();
  } catch {
    ElMessage.error("停止失败");
  } finally {
    actionLoading.value = false;
  }
};

const handleRestart = async () => {
  actionLoading.value = true;
  try {
    await restartDockerServiceAPI();
    ElMessage.success("Docker 服务正在重启");
    await loadStatus();
  } catch {
    ElMessage.error("重启失败");
  } finally {
    actionLoading.value = false;
  }
};

const loadSystemInfo = async () => {
  loadingInfo.value = true;
  try {
    systemInfo.value = await getSystemInfoAPI();
  } catch {
    ElMessage.error("获取系统信息失败");
  } finally {
    loadingInfo.value = false;
  }
};

const loadDiskUsage = async () => {
  loadingDisk.value = true;
  try {
    diskUsage.value = await getDiskUsageAPI();
    if (diskUsage.value) {
      stats.value.containers = diskUsage.value.containers;
      stats.value.images = diskUsage.value.images;
      stats.value.volumes = diskUsage.value.volumes;
    }
  } catch {
    ElMessage.error("获取磁盘使用情况失败");
  } finally {
    loadingDisk.value = false;
  }
};

const loadVersion = async () => {
  loadingVersion.value = true;
  try {
    versionInfo.value = await getVersionAPI();
  } catch {
    ElMessage.error("获取版本信息失败");
  } finally {
    loadingVersion.value = false;
  }
};

const loadNetworks = async () => {
  try {
    const res = await fetch("/api/v1/docker/networks");
    const data = await res.json();
    if (data.networks) {
      stats.value.networks = data.networks.length;
    }
  } catch {
  }
};

onMounted(() => {
  loadStatus();
  loadSystemInfo();
  loadDiskUsage();
  loadVersion();
  loadNetworks();
});
</script>

<style scoped lang="scss">
.dashboard-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: calc(100vh - 50px);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-content {
  .status-item {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 20px;

    .status-label {
      font-size: 16px;
      font-weight: 500;
    }
  }

  .status-actions {
    display: flex;
    gap: 12px;
  }
}

.stat-card {
  margin-bottom: 20px;

  .stat-content {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .stat-icon {
    width: 60px;
    height: 60px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28px;
    color: #ffffff;
  }

  .containers-icon {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  }

  .images-icon {
    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  }

  .volumes-icon {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  }

  .networks-icon {
    background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  }

  .stat-info {
    .stat-value {
      font-size: 28px;
      font-weight: 700;
      color: #303133;
    }

    .stat-label {
      font-size: 14px;
      color: #909399;
      margin-top: 4px;
    }
  }
}

.info-grid,
.version-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 16px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;

  .info-label {
    font-size: 12px;
    color: #909399;
  }

  .info-value {
    font-size: 14px;
    color: #303133;
    word-break: break-all;
  }
}

.disk-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 20px;
}

.disk-item {
  text-align: center;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;

  .disk-label {
    font-size: 12px;
    color: #909399;
    margin-bottom: 8px;
  }

  .disk-value {
    font-size: 20px;
    font-weight: 600;
    color: #303133;
  }
}
</style>