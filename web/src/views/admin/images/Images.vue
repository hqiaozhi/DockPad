<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="images-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>镜像管理</span>
          <div class="header-actions">
            <el-button type="primary" @click="showPullDialog = true">
              <el-icon><Download /></el-icon>
              拉取镜像
            </el-button>
          </div>
        </div>
      </template>

      <div class="table-toolbar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索镜像名称"
          clearable
          style="width: 300px"
          @clear="loadImages"
          @keyup.enter="loadImages"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="loadImages">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table
        :data="filteredImages"
        v-loading="loading"
        stripe
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="repository" label="仓库" min-width="150" />
        <el-table-column prop="tag" label="标签" width="120">
          <template #default="{ row }">
            <el-tag size="small">{{ row.tag }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="image_id" label="镜像ID" min-width="150">
          <template #default="{ row }">
            <span class="image-id">{{ row.image_id.substring(0, 12) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="size" label="大小" width="100" />
        <el-table-column prop="created" label="创建时间" width="180" />
        <el-table-column label="操作" width="340" fixed="right">
          <template #default="{ row }">
            <el-button type="info" size="small" @click="handleInfo(row)">
              详情
            </el-button>
            <el-button type="primary" size="small" @click="handleTag(row)">
              打标签
            </el-button>
            <el-button type="success" size="small" @click="handlePush(row)">
              推送
            </el-button>
            <el-button
              type="danger"
              size="small"
              @click="handleRemove(row)"
              :loading="loadingMap[row.image_id]"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showPullDialog" title="拉取镜像" width="600px">
      <el-form :model="pullForm" label-width="100px">
        <el-form-item label="镜像名称" required>
          <el-input
            v-model="pullForm.image"
            placeholder="例如: nginx:latest 或 nginx"
            :disabled="pulling"
          />
        </el-form-item>
      </el-form>
      <el-scrollbar
        height="200px"
        v-if="pullLogs.length > 0"
        style="margin-top: 12px"
        ref="pullScrollbar"
      >
        <div class="push-logs" ref="pullLogsContainer">
          <div
            v-for="(log, index) in pullLogs"
            :key="index"
            class="push-log-item"
          >
            {{ log }}
          </div>
        </div>
      </el-scrollbar>
      <template #footer>
        <el-button @click="handleClosePull" :disabled="!pulling"
          >关闭</el-button
        >
        <el-button
          type="danger"
          @click="handleCancelPull"
          v-if="pulling"
          :loading="cancellingPull"
        >
          取消拉取
        </el-button>
        <el-button type="primary" @click="handlePull" v-else :loading="pulling">
          拉取
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showTagDialog" title="为镜像打标签" width="500px">
      <el-form :model="tagForm" label-width="100px">
        <el-form-item label="源镜像">
          <el-input v-model="tagForm.name" disabled />
        </el-form-item>
        <el-form-item label="目标镜像" required>
          <el-input
            v-model="tagForm.target"
            placeholder="例如: myregistry.com/myimage:v1"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTagDialog = false">取消</el-button>
        <el-button type="primary" @click="handleTagSubmit" :loading="tagging">
          确认
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showInfoDialog" title="镜像详情" width="900px">
      <div v-if="infoData" class="info-content">
        <pre class="info-json">{{
          JSON.stringify(infoData.data, null, 2)
        }}</pre>
      </div>
    </el-dialog>

    <el-dialog v-model="showSearchDialog" title="搜索远程镜像" width="600px">
      <div class="search-container">
        <el-input
          v-model="searchRepo"
          placeholder="搜索镜像，例如: nginx"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button @click="handleSearch">
              <el-icon><Search /></el-icon>
            </el-button>
          </template>
        </el-input>
        <el-table
          v-loading="searching"
          :data="searchResults"
          stripe
          style="margin-top: 16px"
          max-height="300"
        >
          <el-table-column prop="name" label="镜像名称" min-width="200" />
          <el-table-column prop="star_count" label="星标" width="80" />
          <el-table-column label="官方" width="80">
            <template #default="{ row }">
              <el-tag v-if="row.is_official" type="success" size="small">
                官方
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column
            prop="description"
            label="描述"
            show-overflow-tooltip
          />
        </el-table>
      </div>
    </el-dialog>

    <el-dialog v-model="showPushDialog" title="推送镜像" width="600px">
      <el-form :model="pushForm" label-width="100px">
        <el-form-item label="镜像名称" required>
          <el-input
            v-model="pushForm.image"
            placeholder="例如: myregistry.com/myimage:v1"
            :disabled="pushing"
          />
        </el-form-item>
      </el-form>
      <el-scrollbar
        height="200px"
        v-if="pushLogs.length > 0"
        style="margin-top: 12px"
        ref="pushScrollbar"
      >
        <div class="push-logs" ref="pushLogsContainer">
          <div
            v-for="(log, index) in pushLogs"
            :key="index"
            class="push-log-item"
          >
            {{ log }}
          </div>
        </div>
      </el-scrollbar>
      <template #footer>
        <el-button @click="handleClosePush" :disabled="!pushing"
          >关闭</el-button
        >
        <el-button
          type="danger"
          @click="handleCancelPush"
          v-if="pushing"
          :loading="cancelling"
        >
          取消推送
        </el-button>
        <el-button
          type="primary"
          @click="handlePushSubmit"
          v-else
          :loading="pushing"
        >
          推送
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Download, Search, Refresh } from "@element-plus/icons-vue";
import {
  getImagesAPI,
  getImageAPI,
  pullImageWithProgress,
  cancelPullAPI,
  removeImageAPI,
  tagImageAPI,
  pushImageWithProgress,
  cancelPushAPI,
  searchImagesAPI,
} from "@/api/images";
import type { ImageItem, ImageSearchItem } from "@/types/image";

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB", "TB", "PB"];
  const i = Math.min(
    Math.floor(Math.log(bytes) / Math.log(k)),
    sizes.length - 1,
  );
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + " " + sizes[i];
};

const loading = ref(false);
const images = ref<ImageItem[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showPullDialog = ref(false);
const pulling = ref(false);
const cancellingPull = ref(false);
const pullForm = ref({ image: "" });
const pullLogs = ref<string[]>([]);
const pullScrollbar = ref();
const pullLogsContainer = ref();

const showTagDialog = ref(false);
const tagging = ref(false);
const tagForm = ref({ name: "", target: "" });

const showInfoDialog = ref(false);
const infoData = ref<{ data: Record<string, unknown> } | null>(null);

const showSearchDialog = ref(false);
const searchRepo = ref("");
const searching = ref(false);
const searchResults = ref<ImageSearchItem[]>([]);

const showPushDialog = ref(false);
const pushing = ref(false);
const cancelling = ref(false);
const pushForm = ref({ image: "" });
const pushLogs = ref<string[]>([]);
const pushScrollbar = ref();
const pushLogsContainer = ref();

const filteredImages = computed(() => {
  if (!searchQuery.value) return images.value;
  const query = searchQuery.value.toLowerCase();
  return images.value.filter(
    (img) =>
      img.repository.toLowerCase().includes(query) ||
      img.tag.toLowerCase().includes(query),
  );
});

const loadImages = async () => {
  loading.value = true;
  try {
    const res = await getImagesAPI();
    images.value = res.list || [];
  } catch {
    ElMessage.error("获取镜像列表失败");
  } finally {
    loading.value = false;
  }
};

const handlePull = async () => {
  if (!pullForm.value.image) {
    ElMessage.warning("请输入镜像名称");
    return;
  }
  pulling.value = true;
  pullLogs.value = [];

  const close = pullImageWithProgress(pullForm.value.image, {
    onProgress: (item) => {
      const time = new Date().toLocaleTimeString();
      let log = `[${time}]`;
      if (item.id) {
        log += ` [${item.id.substring(0, 12)}]`;
      }
      log += ` ${item.status}`;
      if (item.progress) {
        log += ` ${item.progress}`;
      } else if (
        item.progressDetail &&
        item.progressDetail.current > 0 &&
        item.progressDetail.total > 0
      ) {
        const current = formatBytes(item.progressDetail.current);
        const total = formatBytes(item.progressDetail.total);
        const percent = (
          (item.progressDetail.current / item.progressDetail.total) *
          100
        ).toFixed(1);
        log += ` ${current} / ${total} (${percent}%)`;
      }
      pullLogs.value.push(log);
      nextTick(() => {
        if (pullScrollbar.value && pullLogsContainer.value) {
          pullScrollbar.value.setScrollTop(
            pullLogsContainer.value.scrollHeight,
          );
        }
      });
    },
    onError: (error) => {
      ElMessage.error(error);
      pulling.value = false;
    },
    onDone: () => {
      ElMessage.success("镜像拉取成功");
      pulling.value = false;
      showPullDialog.value = false;
      pullForm.value.image = "";
      pullLogs.value = [];
      loadImages();
    },
  });

  setTimeout(() => {
    if (pulling.value) {
      close?.();
      ElMessage.error("拉取超时");
      pulling.value = false;
    }
  }, 60000);
};

const handleCancelPull = async () => {
  try {
    cancellingPull.value = true;
    await cancelPullAPI(pullForm.value.image);
    ElMessage.info("已取消拉取");
    pulling.value = false;
    pullLogs.value.push("拉取已取消");
  } catch {
    ElMessage.error("取消拉取失败");
  } finally {
    cancellingPull.value = false;
  }
};

const handleClosePull = () => {
  showPullDialog.value = false;
  pullForm.value.image = "";
  pullLogs.value = [];
};

const handleTag = (row: ImageItem) => {
  tagForm.value.name = `${row.repository}:${row.tag}`;
  tagForm.value.target = "";
  showTagDialog.value = true;
};

const handleTagSubmit = async () => {
  if (!tagForm.value.target) {
    ElMessage.warning("请输入目标镜像");
    return;
  }
  tagging.value = true;
  try {
    await tagImageAPI({
      name: tagForm.value.name,
      target: tagForm.value.target,
    });
    ElMessage.success("标签添加成功");
    showTagDialog.value = false;
    await loadImages();
  } catch {
    ElMessage.error("标签添加失败");
  } finally {
    tagging.value = false;
  }
};

const handlePush = (row: ImageItem) => {
  pushForm.value.image = `${row.repository}:${row.tag}`;
  pushLogs.value = [];
  showPushDialog.value = true;
};

const handlePushSubmit = async () => {
  if (!pushForm.value.image) {
    ElMessage.warning("请输入镜像名称");
    return;
  }
  pushing.value = true;
  pushLogs.value = [];

  const close = pushImageWithProgress(pushForm.value.image, {
    onProgress: (item) => {
      const time = new Date().toLocaleTimeString();
      let log = `[${time}]`;
      if (item.id) {
        log += ` [${item.id.substring(0, 12)}]`;
      }
      log += ` ${item.status}`;
      if (item.progress) {
        log += ` ${item.progress}`;
      } else if (
        item.progressDetail &&
        item.progressDetail.current > 0 &&
        item.progressDetail.total > 0
      ) {
        const current = formatBytes(item.progressDetail.current);
        const total = formatBytes(item.progressDetail.total);
        const percent = (
          (item.progressDetail.current / item.progressDetail.total) *
          100
        ).toFixed(1);
        log += ` ${current} / ${total} (${percent}%)`;
      }
      pushLogs.value.push(log);
      nextTick(() => {
        if (pushScrollbar.value && pushLogsContainer.value) {
          pushScrollbar.value.setScrollTop(
            pushLogsContainer.value.scrollHeight,
          );
        }
      });
    },
    onError: (error) => {
      ElMessage.error(error);
      pushing.value = false;
    },
    onDone: () => {
      ElMessage.success("镜像推送成功");
      pushing.value = false;
      showPushDialog.value = false;
      pushForm.value.image = "";
      pushLogs.value = [];
    },
  });

  setTimeout(() => {
    if (pushing.value) {
      close?.();
      ElMessage.error("推送超时");
      pushing.value = false;
    }
  }, 60000);
};

const handleCancelPush = async () => {
  try {
    cancelling.value = true;
    await cancelPushAPI(pushForm.value.image);
    ElMessage.info("已取消推送");
    pushing.value = false;
    pushLogs.value.push("推送已取消");
  } catch {
    ElMessage.error("取消推送失败");
  } finally {
    cancelling.value = false;
  }
};

const handleClosePush = () => {
  showPushDialog.value = false;
  pushForm.value.image = "";
  pushLogs.value = [];
};

const handleRemove = async (row: ImageItem) => {
  try {
    await ElMessageBox.confirm(
      `确定删除镜像 "${row.repository}:${row.tag}" 吗? 此操作不可恢复!`,
      "警告",
      { type: "warning" },
    );
    loadingMap.value[row.image_id] = true;
    await removeImageAPI({ name: `${row.repository}:${row.tag}` });
    ElMessage.success("镜像已删除");
    await loadImages();
  } catch {
  } finally {
    loadingMap.value[row.image_id] = false;
  }
};

const handleInfo = async (row: ImageItem) => {
  try {
    const res = await getImageAPI({ name: `${row.repository}:${row.tag}` });
    infoData.value = res;
    showInfoDialog.value = true;
  } catch {
    ElMessage.error("获取镜像详情失败");
  }
};

const handleSearch = async () => {
  if (!searchRepo.value) {
    ElMessage.warning("请输入搜索关键词");
    return;
  }
  searching.value = true;
  try {
    const res = await searchImagesAPI({ repository: searchRepo.value });
    searchResults.value = res.list || [];
  } catch {
    ElMessage.error("搜索失败");
  } finally {
    searching.value = false;
  }
};

onMounted(() => {
  loadImages();
});
</script>

<style scoped lang="scss">
.images-page {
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

.image-id {
  font-family: "Courier New", monospace;
  font-size: 12px;
  color: #909399;
}

.search-container {
  .el-input {
    width: 100%;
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

.push-logs {
  padding: 8px 12px;
  font-family: "Courier New", monospace;
  font-size: 12px;
  color: #303133;
  background: #f5f7fa;
  border-radius: 4px;
  min-height: 100px;

  .push-log-item {
    line-height: 1.6;
  }
}
</style>
