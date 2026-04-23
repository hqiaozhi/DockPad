<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="compose-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Compose 项目管理</span>
          <div class="header-actions">
            <el-button type="info" @click="showFileManagerDialog = true">
              <el-icon><Folder /></el-icon>
              文件管理
            </el-button>
            <el-button type="primary" @click="showCreateDialog = true">
              <el-icon><Plus /></el-icon>
              创建项目
            </el-button>
          </div>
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
        <el-table-column prop="name" label="项目名称" min-width="150" />
        <el-table-column
          prop="work_dir"
          label="工作目录"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column
          prop="yaml_path"
          label="配置文件"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="service_count" label="服务数量" width="100" />
        <el-table-column label="操作" width="520" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              @click="handleStart(row)"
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
              type="success"
              size="small"
              @click="handleUp(row)"
              :loading="loadingMap[row.name]"
            >
              创建
            </el-button>
            <el-button
              type="info"
              size="small"
              @click="handleDown(row)"
              :loading="loadingMap[row.name]"
            >
              销毁
            </el-button>
            <el-button type="primary" size="small" @click="handleRestart(row)">
              重启
            </el-button>
            <el-button type="primary" size="small" @click="handleInspect(row)">
              详情
            </el-button>
            <el-button type="primary" size="small" @click="handleLogs(row)">
              日志
            </el-button>
            <el-button
              type="danger"
              size="small"
              @click="handleRemove(row)"
              :loading="loadingMap[row.name]"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="showCreateDialog"
      title="创建 Compose 项目"
      width="1200px"
    >
      <el-form :model="createForm" label-width="120px">
        <el-form-item label="项目目录" required>
          <el-input
            v-model="createForm.dir_path"
            placeholder="项目所在目录路径"
          />
        </el-form-item>
        <el-form-item label="YAML内容" required>
          <div class="yaml-editor-wrapper">
            <div class="editor-container">
              <vue-monaco-editor
                v-model:value="createForm.content"
                theme="vs-dark"
                language="yaml"
                :options="{
                  minimap: { enabled: false },
                  fontSize: 14,
                  lineNumbers: 'on',
                  automaticLayout: true,
                  scrollBeyondLastLine: false,
                  wordWrap: 'on',
                }"
              />
            </div>
            <el-button
              size="small"
              class="select-file-btn"
              @click="openFileSelector"
            >
              选择文件
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="启动项目">
          <el-switch v-model="createForm.start" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">
          创建
        </el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="showLogsDialog"
      title="项目日志"
      width="900px"
      align-center
    >
      <div class="logs-container">
        <pre class="logs-content">{{ logs }}</pre>
      </div>
    </el-dialog>

    <el-dialog
      v-model="showInspectDialog"
      title="项目详情"
      width="700px"
      align-center
    >
      <el-descriptions :column="2" border v-if="inspectData">
        <el-descriptions-item label="项目名称">{{
          inspectData.name
        }}</el-descriptions-item>
        <el-descriptions-item label="服务数量">{{
          inspectData.service_count
        }}</el-descriptions-item>
        <el-descriptions-item label="工作目录" :span="2">{{
          inspectData.work_dir
        }}</el-descriptions-item>
        <el-descriptions-item label="配置文件" :span="2">{{
          inspectData.yaml_path
        }}</el-descriptions-item>
      </el-descriptions>
      <el-divider v-if="inspectData && inspectData.config">配置信息</el-divider>
      <pre v-if="inspectData && inspectData.config" class="config-content">{{
        JSON.stringify(inspectData.config, null, 2)
      }}</pre>
    </el-dialog>

    <el-dialog
      v-model="showFileManagerDialog"
      :title="fileSelectorMode ? '选择 YAML 文件' : '文件管理'"
      width="1000px"
      align-center
    >
      <div class="file-manager">
        <div class="file-toolbar" v-if="!fileSelectorMode">
          <el-breadcrumb :separator-icon="ArrowRight">
            <el-breadcrumb-item @click="navigateToDir('')"
              >根目录</el-breadcrumb-item
            >
            <el-breadcrumb-item
              v-for="(part, index) in breadcrumbPaths"
              :key="index"
              @click="navigateToDir(getPathFromIndex(index))"
            >
              {{ part }}
            </el-breadcrumb-item>
          </el-breadcrumb>
          <div class="file-actions">
            <el-button size="small" @click="showCreateFileDialog = true">
              <el-icon><DocumentAdd /></el-icon>
              新建文件
            </el-button>
            <el-button size="small" @click="showCreateDirDialog = true">
              <el-icon><FolderAdd /></el-icon>
              新建目录
            </el-button>
            <el-button size="small" @click="loadFiles">
              <el-icon><Refresh /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="file-toolbar" v-else>
          <el-breadcrumb :separator-icon="ArrowRight">
            <el-breadcrumb-item @click="navigateToDir('')"
              >根目录</el-breadcrumb-item
            >
            <el-breadcrumb-item
              v-for="(part, index) in breadcrumbPaths"
              :key="index"
              @click="navigateToDir(getPathFromIndex(index))"
            >
              {{ part }}
            </el-breadcrumb-item>
          </el-breadcrumb>
          <div class="file-actions">
            <el-button size="small" @click="showFileManagerDialog = false">
              取消
            </el-button>
          </div>
        </div>

        <el-table
          :data="fileList"
          v-loading="fileLoading"
          stripe
          style="margin-top: 12px"
        >
          <el-table-column label="名称" min-width="300">
            <template #default="{ row }">
              <div
                class="file-name-cell"
                @click="row.is_dir && navigateToDir(row.path)"
              >
                <el-icon v-if="row.is_dir"><Folder /></el-icon>
                <el-icon v-else><Document /></el-icon>
                <span>{{ row.name }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="大小" width="120">
            <template #default="{ row }">
              <span v-if="!row.is_dir">{{ formatSize(row.size) }}</span>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="修改时间" width="180">
            <template #default="{ row }">
              {{ formatTime(row.mod_time) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="{ row }">
              <template v-if="fileSelectorMode">
                <el-button
                  type="primary"
                  size="small"
                  @click="handleSelectFile(row)"
                  v-if="
                    !row.is_dir &&
                    (row.name.endsWith('.yml') || row.name.endsWith('.yaml'))
                  "
                >
                  选择
                </el-button>
              </template>
              <template v-else>
                <el-button
                  type="primary"
                  size="small"
                  @click="handleEditFile(row)"
                  v-if="
                    (!row.is_dir && row.name.endsWith('.yml')) ||
                    row.name.endsWith('.yaml')
                  "
                >
                  编辑
                </el-button>
                <el-button
                  type="danger"
                  size="small"
                  @click="handleDeleteFile(row)"
                >
                  删除
                </el-button>
              </template>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-dialog>

    <el-dialog
      v-model="showCreateFileDialog"
      title="新建文件"
      width="500px"
      align-center
    >
      <el-form :model="createFileForm" label-width="100px">
        <el-form-item label="文件名" required>
          <el-input
            v-model="createFileForm.file_name"
            placeholder="例如: docker-compose.yml"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateFileDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleCreateFile"
          :loading="fileCreating"
          >创建</el-button
        >
      </template>
    </el-dialog>

    <el-dialog
      v-model="showCreateDirDialog"
      title="新建目录"
      width="500px"
      align-center
    >
      <el-form :model="createDirForm" label-width="100px">
        <el-form-item label="目录名" required>
          <el-input v-model="createDirForm.dir_name" placeholder="目录名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDirDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleCreateDir"
          :loading="dirCreating"
          >创建</el-button
        >
      </template>
    </el-dialog>

    <el-dialog
      v-model="showEditorDialog"
      title="编辑文件"
      width="1200px"
      align-center
    >
      <div class="yaml-editor">
        <vue-monaco-editor
          v-model:value="editingContent"
          theme="vs-dark"
          language="yaml"
          width="100%"
          height="600px"
          :options="{
            minimap: { enabled: false },
            fontSize: 14,
            lineNumbers: 'on',
            automaticLayout: true,
            scrollBeyondLastLine: false,
            wordWrap: 'on',
          }"
        />
      </div>
      <template #footer>
        <el-button @click="showEditorDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveFile" :loading="savingFile"
          >保存</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Plus,
  Search,
  Refresh,
  Folder,
  Document,
  FolderAdd,
  DocumentAdd,
  ArrowRight,
} from "@element-plus/icons-vue";
import type { ProjectInfo, InspectProjectRes, FileInfo } from "@/types/compose";
import {
  getComposeProjectsAPI,
  createComposeProjectAPI,
  removeComposeProjectAPI,
  getComposeProjectLogsAPI,
  restartComposeProjectAPI,
  upComposeProjectAPI,
  downComposeProjectAPI,
  startComposeProjectAPI,
  stopComposeProjectAPI,
  inspectComposeProjectAPI,
  listFilesAPI,
  createFileAPI,
  updateFileAPI,
  deleteFileAPI,
  readFileAPI,
  validateYamlContentAPI,
} from "@/api/compose";

const loading = ref(false);
const projects = ref<ProjectInfo[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showCreateDialog = ref(false);
const creating = ref(false);
const createForm = ref({ dir_path: "", content: "", start: false });

const showLogsDialog = ref(false);
const logs = ref("");
const currentProject = ref<ProjectInfo | null>(null);

const showInspectDialog = ref(false);
const inspectData = ref<InspectProjectRes | null>(null);

const showFileManagerDialog = ref(false);
const fileList = ref<FileInfo[]>([]);
const fileLoading = ref(false);
const currentDir = ref("");
const fileSelectorMode = ref(false);
const fileSelectorCallback = ref<
  ((content: string, path: string) => void) | null
>(null);

const showCreateFileDialog = ref(false);
const fileCreating = ref(false);
const createFileForm = ref({ file_name: "" });

const showCreateDirDialog = ref(false);
const dirCreating = ref(false);
const createDirForm = ref({ dir_name: "" });

const showEditorDialog = ref(false);
const editingFilePath = ref("");
const editingContent = ref("");
const savingFile = ref(false);

const breadcrumbPaths = computed(() => {
  if (!currentDir.value) return [];
  return currentDir.value.split("/").filter((p) => p);
});

const getPathFromIndex = (index: number) => {
  return breadcrumbPaths.value.slice(0, index + 1).join("/");
};

const filteredProjects = computed(() => {
  if (!searchQuery.value) return projects.value;
  const query = searchQuery.value.toLowerCase();
  return projects.value.filter((p) => p.name.toLowerCase().includes(query));
});

const getStatusType = (status: string) => {
  const s = status.toLowerCase();
  if (s.includes("running") || s.includes("up")) return "success";
  if (s.includes("stopped") || s.includes("down") || s.includes("exited"))
    return "danger";
  if (s.includes("restarting") || s.includes("paused")) return "warning";
  return "info";
};

const loadProjects = async () => {
  loading.value = true;
  try {
    const res = await getComposeProjectsAPI();
    projects.value = res.projects || [];
  } catch {
    ElMessage.error("获取项目列表失败");
  } finally {
    loading.value = false;
  }
};

const handleCreate = async () => {
  if (!createForm.value.dir_path) {
    ElMessage.warning("请输入项目目录");
    return;
  }
  if (!createForm.value.content) {
    ElMessage.warning("请输入YAML内容");
    return;
  }
  creating.value = true;
  try {
    const validateRes = await validateYamlContentAPI({
      yaml_content: createForm.value.content,
    });
    if (!validateRes.valid) {
      ElMessage.error("YAML格式错误: " + validateRes.errors?.join(", "));
      return;
    }
    await createComposeProjectAPI(createForm.value);
    ElMessage.success("项目创建成功");
    showCreateDialog.value = false;
    createForm.value = { dir_path: "", content: "", start: false };
    await loadProjects();
  } catch {
    ElMessage.error("项目创建失败");
  } finally {
    creating.value = false;
  }
};

const handleStart = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(
      `确定启动已停止的项目 "${project.name}" 吗?`,
      "提示",
    );
    loadingMap.value[project.name] = true;
    await startComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("项目正在启动");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleStop = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(`确定停止项目 "${project.name}" 吗?`, "提示");
    loadingMap.value[project.name] = true;
    await stopComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("项目已停止");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleUp = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(`确定重建项目 "${project.name}" 吗?`, "提示");
    loadingMap.value[project.name] = true;
    await upComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("项目正在重建");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleDown = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(
      `确定销毁项目 "${project.name}" 的容器吗?`,
      "提示",
    );
    loadingMap.value[project.name] = true;
    await downComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("容器已销毁");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleRestart = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(`确定重启项目 "${project.name}" 吗?`, "提示");
    loadingMap.value[project.name] = true;
    await restartComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("项目正在重启");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleRemove = async (project: ProjectInfo) => {
  try {
    await ElMessageBox.confirm(
      `确定删除项目 "${project.name}" 吗? 这将停止并删除所有相关容器!`,
      "警告",
      { type: "warning" },
    );
    loadingMap.value[project.name] = true;
    await removeComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    ElMessage.success("项目已删除");
    await loadProjects();
  } catch {
  } finally {
    loadingMap.value[project.name] = false;
  }
};

const handleLogs = async (project: ProjectInfo) => {
  currentProject.value = project;
  logs.value = "加载中...";
  showLogsDialog.value = true;
  try {
    const res = await getComposeProjectLogsAPI({
      name: project.name,
      tail: 100,
    });
    logs.value = res.logs || "无日志内容";
  } catch {
    logs.value = "加载日志失败";
  }
};

const handleInspect = async (project: ProjectInfo) => {
  try {
    const res = await inspectComposeProjectAPI({
      name: project.name,
      yaml_path: project.yaml_path,
    });
    inspectData.value = res;
    showInspectDialog.value = true;
  } catch {
    ElMessage.error("获取项目详情失败");
  }
};

const openFileSelector = () => {
  currentDir.value = "";
  fileSelectorMode.value = true;
  fileSelectorCallback.value = (content: string, path: string) => {
    createForm.value.content = content;
    createForm.value.dir_path =
      path.substring(0, path.lastIndexOf("/")) || path;
    showFileManagerDialog.value = false;
    fileSelectorMode.value = false;
  };
  showFileManagerDialog.value = true;
  loadFiles();
};

const loadFiles = async () => {
  fileLoading.value = true;
  try {
    const res = await listFilesAPI({ dir_path: currentDir.value });
    fileList.value = res.files || [];
  } catch {
    ElMessage.error("加载文件列表失败");
  } finally {
    fileLoading.value = false;
  }
};

const navigateToDir = (path: string) => {
  currentDir.value = path;
  loadFiles();
};

const handleCreateFile = async () => {
  if (!createFileForm.value.file_name) {
    ElMessage.warning("请输入文件名");
    return;
  }
  fileCreating.value = true;
  try {
    await createFileAPI({
      dir_path: currentDir.value,
      file_name: createFileForm.value.file_name,
      content: "",
      is_dir: false,
    });
    ElMessage.success("文件创建成功");
    showCreateFileDialog.value = false;
    createFileForm.value = { file_name: "" };
    await loadFiles();
  } catch {
    ElMessage.error("文件创建失败");
  } finally {
    fileCreating.value = false;
  }
};

const handleCreateDir = async () => {
  if (!createDirForm.value.dir_name) {
    ElMessage.warning("请输入目录名");
    return;
  }
  dirCreating.value = true;
  try {
    await createFileAPI({
      dir_path: currentDir.value,
      file_name: createDirForm.value.dir_name,
      is_dir: true,
    });
    ElMessage.success("目录创建成功");
    showCreateDirDialog.value = false;
    createDirForm.value = { dir_name: "" };
    await loadFiles();
  } catch {
    ElMessage.error("目录创建失败");
  } finally {
    dirCreating.value = false;
  }
};

const handleEditFile = async (file: FileInfo) => {
  try {
    const res = await readFileAPI({ file_path: file.path });
    editingFilePath.value = file.path;
    editingContent.value = res.content || "";
    showEditorDialog.value = true;
  } catch {
    ElMessage.error("读取文件失败");
  }
};

const handleSelectFile = async (file: FileInfo) => {
  try {
    const res = await readFileAPI({ file_path: file.path });
    if (fileSelectorCallback.value) {
      fileSelectorCallback.value(res.content || "", file.path);
    }
  } catch {
    ElMessage.error("读取文件失败");
  }
};

const handleSaveFile = async () => {
  savingFile.value = true;
  try {
    await updateFileAPI({
      file_path: editingFilePath.value,
      content: editingContent.value,
    });
    ElMessage.success("文件保存成功");
    showEditorDialog.value = false;
  } catch {
    ElMessage.error("文件保存失败");
  } finally {
    savingFile.value = false;
  }
};

const handleDeleteFile = async (file: FileInfo) => {
  try {
    await ElMessageBox.confirm(
      `确定删除 ${file.is_dir ? "目录" : "文件"} "${file.name}" 吗?`,
      "警告",
      { type: "warning" },
    );
    await deleteFileAPI({ file_path: file.path });
    ElMessage.success("删除成功");
    await loadFiles();
  } catch {}
};

const formatSize = (bytes: number) => {
  if (bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
};

const formatTime = (timestamp: number) => {
  return new Date(timestamp * 1000).toLocaleString();
};

onMounted(() => {
  loadProjects();
});

watch(showFileManagerDialog, (val) => {
  if (val) {
    currentDir.value = "";
    loadFiles();
  }
});
</script>

<style scoped lang="scss">
.compose-page {
  padding: 20px;
  height: 100%;
  box-sizing: border-box;
  overflow-y: auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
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

.config-content {
  background: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  max-height: 400px;
  overflow-y: auto;
  font-family: "Courier New", monospace;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
}

.file-manager {
  .file-toolbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .file-actions {
    display: flex;
    gap: 8px;
  }

  .file-name-cell {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;

    &:hover {
      color: var(--el-color-primary);
    }
  }
}

.yaml-editor-wrapper {
  position: relative;
  width: 100%;

  .select-file-btn {
    position: absolute;
    top: 8px;
    right: 8px;
    z-index: 1;
  }

  .editor-container {
    width: 100%;
    height: 400px;
    border: 1px solid #3c3c3c;
    border-radius: 4px;
    overflow: hidden;
  }
}

.yaml-editor {
  width: 100%;
  min-height: 400px;
  border: 1px solid #3c3c3c;
  border-radius: 4px;
  overflow: hidden;
}
</style>
