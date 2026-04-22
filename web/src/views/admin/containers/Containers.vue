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
        <el-table-column
          prop="image"
          label="镜像"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column
          prop="ports"
          label="端口映射"
          min-width="150"
          show-overflow-tooltip
        />
        <el-table-column
          prop="command"
          label="命令"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column label="操作" width="380" fixed="right">
          <template #default="{ row }">
            <el-button type="info" size="small" @click="handleInfo(row)">
              详情
            </el-button>
            <el-button
              v-if="isContainerRunning(row.status)"
              type="success"
              size="small"
              @click="handleTerminal(row)"
            >
              终端
            </el-button>
            <el-button
              v-if="isContainerRunning(row.status)"
              type="warning"
              size="small"
              @click="handleStop(row)"
              :loading="row.loading"
            >
              停止
            </el-button>
            <el-button
              v-else
              type="success"
              size="small"
              @click="handleStart(row)"
              :loading="row.loading"
            >
              启动
            </el-button>
            <el-button
              type="info"
              size="small"
              @click="handleRestart(row)"
              :loading="row.loading"
            >
              重启
            </el-button>
            <el-button type="primary" size="small" @click="handleLogs(row)">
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

    <el-dialog v-model="showCreateDialog" title="创建容器" width="800px">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本信息" name="basic">
          <el-form :model="createForm" label-width="120px">
            <el-form-item label="镜像" required>
              <el-select
                v-model="createForm.image"
                filterable
                remote
                allow-create
                default-first-option
                placeholder="选择镜像或输入新镜像名"
                :remote-method="searchImages"
                :loading="imagesLoading"
                style="width: 100%"
              >
                <el-option
                  v-for="img in images"
                  :key="img.image_id"
                  :label="img.repository + ':' + img.tag"
                  :value="img.repository + ':' + img.tag"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="容器名称">
              <el-input
                v-model="createForm.name"
                placeholder="可选，不填则自动生成"
              />
            </el-form-item>
            <el-form-item label="启动命令">
              <el-input
                v-model="commandInput"
                placeholder="例如: nginx -g 'daemon off;'"
              />
              <span class="form-tip">多个命令用空格分隔</span>
            </el-form-item>
            <el-form-item label="工作目录">
              <el-input
                v-model="createForm.work_dir"
                placeholder="例如: /app"
              />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="端口映射" name="ports">
          <div class="port-mappings">
            <div
              v-for="(port, index) in createForm.ports"
              :key="index"
              class="port-row"
            >
              <el-input
                v-model="port.host_ip"
                placeholder="主机IP"
                style="width: 120px"
              />
              <el-input-number
                v-model="port.host_port"
                :min="1"
                :max="65535"
                placeholder="主机端口"
                style="width: 120px"
              />
              <span class="port-separator">:</span>
              <el-input-number
                v-model="port.container_port"
                :min="1"
                :max="65535"
                placeholder="容器端口"
                style="width: 120px"
              />
              <el-select v-model="port.protocol" style="width: 80px">
                <el-option label="TCP" value="tcp" />
                <el-option label="UDP" value="udp" />
              </el-select>
              <el-button @click="removePort(index)" :icon="Delete" circle />
            </div>
            <el-button @click="addPort" type="primary" plain>
              <el-icon><Plus /></el-icon>
              添加端口映射
            </el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="环境变量" name="env">
          <div class="env-list">
            <div
              v-for="(env, index) in createForm.env"
              :key="index"
              class="env-row"
            >
              <el-input
                v-model="env.key"
                placeholder="变量名"
                style="width: 200px"
              />
              <span class="env-separator">=</span>
              <el-input
                v-model="env.value"
                placeholder="变量值"
                style="flex: 1"
              />
              <el-button @click="removeEnv(index)" :icon="Delete" circle />
            </div>
            <el-button @click="addEnv" type="primary" plain>
              <el-icon><Plus /></el-icon>
              添加环境变量
            </el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="存储挂载" name="volumes">
          <div class="volume-list">
            <div
              v-for="(mount, index) in createForm.mounts"
              :key="index"
              class="volume-row"
            >
              <el-input
                v-model="mount.source"
                placeholder="主机路径或卷名"
                style="flex: 1"
              />
              <span class="volume-separator">:</span>
              <el-input
                v-model="mount.destination"
                placeholder="容器内挂载点"
                style="flex: 1"
              />
              <el-select v-model="mount.mode" style="width: 80px">
                <el-option label="读写" value="rw" />
                <el-option label="只读" value="ro" />
              </el-select>
              <el-select v-model="mount.type" style="width: 100px">
                <el-option label="绑定" value="bind" />
                <el-option label="卷" value="volume" />
              </el-select>
              <el-button @click="removeMount(index)" :icon="Delete" circle />
            </div>
            <el-button @click="addMount" type="primary" plain>
              <el-icon><Plus /></el-icon>
              添加存储挂载
            </el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="网络" name="network">
          <el-form :model="createForm" label-width="100px">
            <el-form-item label="网络模式">
              <el-select v-model="networkMode" style="width: 100%">
                <el-option label="bridge" value="bridge" />
                <el-option label="host" value="host" />
                <el-option label="none" value="none" />
                <el-option label="自定义" value="custom" />
              </el-select>
            </el-form-item>
            <el-form-item label="自定义网络" v-if="networkMode === 'custom'">
              <el-select
                v-model="createForm.networks"
                multiple
                placeholder="选择网络"
                style="width: 100%"
              >
                <el-option label="bridge" value="bridge" />
                <el-option label="host" value="host" />
              </el-select>
            </el-form-item>
            <el-form-item label="DNS服务器">
              <el-input
                v-model="dnsServersInput"
                placeholder="DNS服务器，多个用逗号分隔"
              />
            </el-form-item>
            <el-form-item label="DNS搜索域">
              <el-input
                v-model="dnsSearchInput"
                placeholder="例如: example.com"
              />
            </el-form-item>
            <el-form-item label="额外hosts">
              <div
                v-for="(host, index) in extraHosts"
                :key="index"
                class="host-row"
              >
                <el-input v-model="host.value" placeholder="host:IP" />
                <el-button @click="removeHost(index)" :icon="Delete" circle />
              </div>
              <el-button @click="addHost" type="primary" plain size="small">
                <el-icon><Plus /></el-icon>
                添加
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="资源限制" name="resources">
          <el-form :model="createForm" label-width="120px">
            <el-form-item label="内存限制">
              <el-input-number
                v-model="memoryMB"
                :min="0"
                :step="128"
                placeholder="MB"
              />
              <span class="form-tip">0 表示不限制</span>
            </el-form-item>
            <el-form-item label="内存+Swap">
              <el-input-number
                v-model="memorySwapMB"
                :min="0"
                :step="128"
                placeholder="MB"
              />
            </el-form-item>
            <el-form-item label="CPU核心数">
              <el-input-number
                v-model="createForm.cpu_count"
                :min="0"
                :max="16"
                placeholder="核心数"
              />
            </el-form-item>
            <el-form-item label="CPU权重">
              <el-input-number
                v-model="createForm.cpu_shares"
                :min="0"
                :max="1024"
                placeholder="权重"
              />
            </el-form-item>
            <el-form-item label="CPU配额">
              <el-input-number
                v-model="createForm.cpu_quota"
                :min="0"
                :step="1000"
                placeholder="微秒"
              />
            </el-form-item>
            <el-form-item label="重启策略">
              <el-select
                v-model="createForm.restart_policy"
                style="width: 100%"
              >
                <el-option label="不自动重启" value="no" />
                <el-option label="始终重启" value="always" />
                <el-option label="除非停止" value="unless-stopped" />
                <el-option label="失败时重启" value="on-failure" />
              </el-select>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="特权功能" name="privileges">
          <el-form :model="createForm" label-width="120px">
            <el-form-item label="特权模式">
              <el-switch v-model="createForm.privileged" />
              <span class="form-tip">允许容器访问所有设备</span>
            </el-form-item>
            <el-form-item label="只读根文件系统">
              <el-switch v-model="createForm.readonly_rootfs" />
            </el-form-item>
            <el-form-item label="添加Capabilities">
              <el-select
                v-model="createForm.cap_add"
                multiple
                placeholder="选择"
                style="width: 100%"
              >
                <el-option label="SYS_ADMIN" value="SYS_ADMIN" />
                <el-option label="NET_ADMIN" value="NET_ADMIN" />
                <el-option label="SYS_MODULE" value="SYS_MODULE" />
                <el-option label="SYS_RAWIO" value="SYS_RAWIO" />
                <el-option label="DAC_READ_SEARCH" value="DAC_READ_SEARCH" />
              </el-select>
            </el-form-item>
            <el-form-item label="删除Capabilities">
              <el-select
                v-model="createForm.cap_drop"
                multiple
                placeholder="选择"
                style="width: 100%"
              >
                <el-option label="ALL" value="ALL" />
                <el-option label="NET_ADMIN" value="NET_ADMIN" />
                <el-option label="SYS_ADMIN" value="SYS_ADMIN" />
              </el-select>
            </el-form-item>
            <el-form-item label="补充组">
              <el-select
                v-model="createForm.group_add"
                multiple
                placeholder="选择"
                style="width: 100%"
              >
                <el-option label="root" value="root" />
                <el-option label="docker" value="docker" />
              </el-select>
            </el-form-item>
            <el-form-item label="安全选项">
              <el-input
                v-model="securityOptInput"
                placeholder="例如: seccomp=unconfined"
              />
            </el-form-item>
            <el-form-item label="IPC模式">
              <el-select v-model="createForm.ipc_mode" style="width: 100%">
                <el-option label="default" value="" />
                <el-option label="host" value="host" />
              </el-select>
            </el-form-item>
            <el-form-item label="PID模式">
              <el-select v-model="createForm.pid_mode" style="width: 100%">
                <el-option label="default" value="" />
                <el-option label="host" value="host" />
              </el-select>
            </el-form-item>
            <el-form-item label="UTS模式">
              <el-select v-model="createForm.uts_mode" style="width: 100%">
                <el-option label="default" value="" />
                <el-option label="host" value="host" />
              </el-select>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>

      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating"
          >创建</el-button
        >
      </template>
    </el-dialog>

    <el-dialog v-model="showLogsDialog" title="容器日志" width="800px">
      <div class="logs-container">
        <div class="logs-toolbar">
          <el-input-number
            v-model="logsTail"
            :min="10"
            :max="1000"
            :step="10"
            placeholder="日志行数"
          />
          <el-button @click="loadLogs">刷新</el-button>
        </div>
        <pre class="logs-content">{{ logs }}</pre>
      </div>
    </el-dialog>

    <el-dialog v-model="showInfoDialog" title="容器详情" width="900px">
      <div v-if="infoData" class="info-content">
        <pre class="info-json">{{
          JSON.stringify(infoData.data, null, 2)
        }}</pre>
      </div>
    </el-dialog>

    <el-dialog
      v-model="showTerminalDialog"
      title="容器终端"
      width="900px"
      fullscreen
      @closed="onTerminalClosed"
    >
      <div class="terminal-wrapper">
        <div class="terminal-toolbar">
          <span>容器: {{ terminalContainer }}</span>
          <el-select
            v-model="terminalCommand"
            style="width: 150px"
            :disabled="terminalConnected"
          >
            <el-option label="/bin/sh" value="/bin/sh" />
            <el-option label="/bin/bash" value="/bin/bash" />
            <el-option label="/bin/ash" value="/bin/ash" />
          </el-select>
          <el-button
            type="primary"
            @click="connectTerminal"
            :loading="connecting"
            :disabled="terminalConnected"
          >
            {{ terminalConnected ? "已连接" : "连接" }}
          </el-button>
          <el-button
            type="danger"
            @click="disconnectTerminal"
            :disabled="!terminalConnected"
          >
            断开
          </el-button>
        </div>
        <div ref="terminalRef" class="terminal-content"></div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from "vue";
import { ElMessage } from "element-plus";
import { Plus, Delete, Search, Refresh } from "@element-plus/icons-vue";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import {
  getContainersAPI,
  createContainerAPI,
  startContainerAPI,
  stopContainerAPI,
  restartContainerAPI,
  removeContainerAPI,
  getContainerLogsAPI,
  getContainerAPI,
  createTerminalAPI,
} from "@/api/containers";
import { formattedBaseURL } from "@/api/request";
import WebSocketManager from "@/utils/websocket";
import { getImagesAPI } from "@/api/images";
import type { ContainerItem, CreateContainerReq } from "@/types/container";
import type { ImageItem } from "@/types/image";

const loading = ref(false);
const containers = ref<ContainerItem[]>([]);
const searchQuery = ref("");

const showCreateDialog = ref(false);
const creating = ref(false);
const activeTab = ref("basic");
const images = ref<ImageItem[]>([]);
const imagesLoading = ref(false);

const createForm = ref<CreateContainerReq>({
  image: "",
  name: "",
  command: [],
  work_dir: "",
  env: [],
  ports: [],
  mounts: [],
  networks: [],
  memory: 0,
  memory_swap: 0,
  cpu_count: 0,
  cpu_shares: 0,
  cpu_quota: 0,
  restart_policy: "no",
  privileged: false,
  readonly_rootfs: false,
  cap_add: [],
  cap_drop: [],
  group_add: [],
  security_opt: [],
  ipc_mode: "",
  pid_mode: "",
  uts_mode: "",
  dns_servers: [],
  dns_search: [],
  extra_hosts: [],
});

const commandInput = ref("");
const memoryMB = ref(0);
const memorySwapMB = ref(0);
const networkMode = ref("bridge");
const dnsServersInput = ref("");
const dnsSearchInput = ref("");
const securityOptInput = ref("");
const extraHosts = ref<{ value: string }[]>([]);

const showLogsDialog = ref(false);
const logs = ref("");
const logsTail = ref(100);
const currentContainerId = ref("");

const showInfoDialog = ref(false);
const infoData = ref<{ data: Record<string, unknown> } | null>(null);

const showTerminalDialog = ref(false);
const terminalRef = ref<HTMLElement | null>(null);
const terminalContainer = ref("");
const terminalCommand = ref("/bin/sh");
const terminalContainerId = ref("");
const terminalConnected = ref(false);
const connecting = ref(false);
let terminal: Terminal | null = null;
let fitAddon: FitAddon | null = null;
let wsManager: WebSocketManager | null = null;

const filteredContainers = computed(() => {
  if (!searchQuery.value) return containers.value;
  const query = searchQuery.value.toLowerCase();
  return containers.value.filter(
    (c) =>
      c.name.toLowerCase().includes(query) ||
      c.image.toLowerCase().includes(query),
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

const isContainerRunning = (status: string) => {
  const s = status.toLowerCase();
  return s.includes("up") || s.includes("running");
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

const searchImages = async (query: string) => {
  imagesLoading.value = true;
  try {
    const res = await getImagesAPI();
    let list = res.list || [];
    if (query) {
      const lowerQuery = query.toLowerCase();
      list = list.filter(
        (img) =>
          img.repository.toLowerCase().includes(lowerQuery) ||
          img.tag.toLowerCase().includes(lowerQuery),
      );
    }
    images.value = list;
  } catch {
  } finally {
    imagesLoading.value = false;
  }
};

const addPort = () => {
  createForm.value.ports?.push({
    host_ip: "",
    host_port: 0,
    container_port: 0,
    protocol: "tcp",
  });
};

const removePort = (index: number) => {
  createForm.value.ports?.splice(index, 1);
};

const addEnv = () => {
  if (!createForm.value.env) createForm.value.env = [];
  createForm.value.env.push({ key: "", value: "" });
};

const removeEnv = (index: number) => {
  createForm.value.env?.splice(index, 1);
};

const addMount = () => {
  if (!createForm.value.mounts) createForm.value.mounts = [];
  createForm.value.mounts.push({
    source: "",
    destination: "",
    mode: "rw",
    type: "bind",
  });
};

const removeMount = (index: number) => {
  createForm.value.mounts?.splice(index, 1);
};

const addHost = () => {
  extraHosts.value.push({ value: "" });
};

const removeHost = (index: number) => {
  extraHosts.value.splice(index, 1);
};

const handleCreate = async () => {
  if (!createForm.value.image) {
    ElMessage.warning("请输入镜像名称");
    return;
  }

  if (commandInput.value) {
    createForm.value.command = commandInput.value
      .split(" ")
      .filter((c) => c.trim());
  }

  if (memoryMB.value > 0) {
    createForm.value.memory = memoryMB.value * 1024 * 1024;
  }
  if (memorySwapMB.value > 0) {
    createForm.value.memory_swap = memorySwapMB.value * 1024 * 1024;
  }

  if (securityOptInput.value) {
    createForm.value.security_opt = securityOptInput.value
      .split(",")
      .map((s) => s.trim());
  }

  if (extraHosts.value.length > 0) {
    createForm.value.extra_hosts = extraHosts.value
      .map((h) => h.value)
      .filter((h) => h);
  }

  creating.value = true;
  try {
    const data: CreateContainerReq = { ...createForm.value };
    data.ports = data.ports?.filter((p) => p.container_port);
    data.env = data.env?.filter((e) => e.key);
    data.mounts = data.mounts?.filter((m) => m.source && m.destination);

    await createContainerAPI(data);
    ElMessage.success("容器创建成功");
    showCreateDialog.value = false;
    resetForm();
    await loadContainers();
  } catch {
    ElMessage.error("创建容器失败");
  } finally {
    creating.value = false;
  }
};

const resetForm = () => {
  createForm.value = {
    image: "",
    name: "",
    command: [],
    work_dir: "",
    env: [],
    ports: [],
    mounts: [],
    networks: [],
    memory: 0,
    memory_swap: 0,
    cpu_count: 0,
    cpu_shares: 0,
    cpu_quota: 0,
    restart_policy: "no",
    privileged: false,
    readonly_rootfs: false,
    cap_add: [],
    cap_drop: [],
    group_add: [],
    security_opt: [],
    ipc_mode: "",
    pid_mode: "",
    uts_mode: "",
    dns_servers: [],
    dns_search: [],
    extra_hosts: [],
  };
  commandInput.value = "";
  memoryMB.value = 0;
  memorySwapMB.value = 0;
  networkMode.value = "bridge";
  dnsServersInput.value = "";
  dnsSearchInput.value = "";
  securityOptInput.value = "";
  extraHosts.value = [];
  activeTab.value = "basic";
};

const handleStart = async (row: ContainerItem) => {
  try {
    await startContainerAPI({ id: row.id });
    ElMessage.success("容器已启动");
    await loadContainers();
  } catch {
    ElMessage.error("启动失败");
  }
};

const handleStop = async (row: ContainerItem) => {
  try {
    await stopContainerAPI({ id: row.id });
    ElMessage.success("容器已停止");
    await loadContainers();
  } catch {
    ElMessage.error("停止失败");
  }
};

const handleRestart = async (row: ContainerItem) => {
  try {
    await restartContainerAPI({ id: row.id });
    ElMessage.success("容器正在重启");
    await loadContainers();
  } catch {
    ElMessage.error("重启失败");
  }
};

const handleRemove = async (row: ContainerItem) => {
  try {
    await removeContainerAPI({ id: row.id });
    ElMessage.success("容器已删除");
    await loadContainers();
  } catch {
    ElMessage.error("删除失败");
  }
};

const handleInfo = async (row: ContainerItem) => {
  try {
    const res = await getContainerAPI({ id: row.id });
    infoData.value = res;
    showInfoDialog.value = true;
  } catch {
    ElMessage.error("获取容器详情失败");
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

const handleTerminal = (row: ContainerItem) => {
  terminalContainer.value = row.name;
  terminalContainerId.value = row.id;
  terminalCommand.value = "/bin/sh";
  terminalConnected.value = false;
  showTerminalDialog.value = true;
  nextTick(() => {
    initTerminal();
  });
};

const initTerminal = () => {
  if (!terminalRef.value || terminal) return;

  terminal = new Terminal({
    cursorBlink: true,
    fontSize: 14,
    fontFamily: "Courier New, monospace",
    theme: {
      background: "#1e1e1e",
      foreground: "#d4d4d4",
    },
  });

  fitAddon = new FitAddon();
  terminal.loadAddon(fitAddon);
  terminal.open(terminalRef.value);
  fitAddon.fit();
};

const buildWsUrl = (sessionId: string): string => {
  let wsProtocol: string;
  let wsHost: string;

  try {
    const url = new URL(formattedBaseURL);
    wsProtocol = url.protocol === "https:" ? "wss:" : "ws:";
    wsHost = url.host;
  } catch {
    wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    wsHost = window.location.host;
  }

  return `${wsProtocol}//${wsHost}/api/v1/terminal?sessionId=${sessionId}`;
};

const connectTerminal = async () => {
  if (!terminal || terminalConnected.value) return;

  connecting.value = true;
  try {
    const res = await createTerminalAPI({
      containerId: terminalContainerId.value,
    });
    const sessionId = res.sessionId;
    const wsUrl = buildWsUrl(sessionId);

    wsManager = new WebSocketManager({
      url: wsUrl,
      onOpen: () => {
        terminalConnected.value = true;
        ElMessage.success("终端已连接");
        terminal?.write("\r\n\x1b[32mConnected to container\x1b[0m\r\n");
      },
      onClose: () => {
        terminalConnected.value = false;
        terminal?.write("\r\n\x1b[33mDisconnected\x1b[0m\r\n");
      },
      onError: () => {
        ElMessage.error("WebSocket 连接错误");
      },
      onMessage: (msg) => {
        if (msg.type === "text" && typeof msg.data === "string") {
          terminal?.write(msg.data);
        } else if (msg.type === "binary" && msg.data instanceof ArrayBuffer) {
          const text = new TextDecoder().decode(msg.data);
          terminal?.write(text);
        }
      },
    });

    wsManager.connect();

    terminal.onData((data) => {
      wsManager?.send(data);
    });

    terminal.onResize(({ cols, rows }) => {
      wsManager?.send(`\x1b[8;${rows};${cols}t`);
    });
  } catch {
    ElMessage.error("创建终端会话失败");
  } finally {
    connecting.value = false;
  }
};

const disconnectTerminal = () => {
  wsManager?.close();
  wsManager = null;
  terminalConnected.value = false;
};

const onTerminalClosed = () => {
  disconnectTerminal();
  if (terminal) {
    terminal.dispose();
    terminal = null;
  }
};

watch(showCreateDialog, (val) => {
  if (val) {
    searchImages("");
  }
});

onMounted(() => {
  loadContainers();
});

onUnmounted(() => {
  wsManager?.close();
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
.env-list,
.volume-list {
  width: 100%;
}

.port-row,
.env-row,
.volume-row,
.host-row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 8px;
}

.port-separator,
.env-separator,
.volume-separator {
  color: #909399;
  min-width: 20px;
}

.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 12px;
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

.info-content {
  max-height: 70vh;
  overflow-y: auto;

  .info-json {
    background: #1e1e1e;
    color: #d4d4d4;
    padding: 16px;
    border-radius: 4px;
    font-family: "Courier New", monospace;
    font-size: 12px;
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-all;
    margin: 0;
  }
}

.terminal-wrapper {
  height: calc(100vh - 200px);
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  border-radius: 4px;
  overflow: hidden;

  .terminal-toolbar {
    display: flex;
    gap: 12px;
    align-items: center;
    padding: 12px;
    background: #2d2d2d;
    color: #d4d4d4;

    span {
      flex: 1;
    }
  }

  .terminal-content {
    flex: 1;
    padding: 8px;
    overflow: hidden;

    :deep(.xterm) {
      height: 100%;
    }

    :deep(.xterm-viewport) {
      overflow-y: auto;
    }
  }
}

.mono-text {
  font-family: "Courier New", monospace;
  font-size: 12px;
}
</style>
