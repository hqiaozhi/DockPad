<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="volumes-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>卷管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            创建卷
          </el-button>
        </div>
      </template>

      <div class="table-toolbar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索卷名称"
          clearable
          style="width: 300px"
          @clear="loadVolumes"
          @keyup.enter="loadVolumes"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="loadVolumes">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table
        :data="filteredVolumes"
        v-loading="loading"
        stripe
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="name" label="卷名称" min-width="200" />
        <el-table-column prop="driver" label="驱动类型" width="120" />
        <el-table-column
          prop="mountpoint"
          label="挂载点"
          min-width="300"
          show-overflow-tooltip
        />
        <el-table-column label="标签" width="150">
          <template #default="{ row }">
            <template v-if="row.labels && Object.keys(row.labels).length > 0">
              <el-tag
                v-for="(value, key) in row.labels"
                :key="key"
                size="small"
                style="margin-right: 4px"
              >
                {{ key }}: {{ value }}
              </el-tag>
            </template>
            <span v-else class="no-labels">无</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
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

    <el-dialog v-model="showCreateDialog" title="创建卷" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="卷名称" required>
          <el-input v-model="createForm.name" placeholder="输入卷名称" />
        </el-form-item>
        <el-form-item label="驱动类型">
          <el-select
            v-model="createForm.driver"
            placeholder="选择驱动类型"
            style="width: 100%"
          >
            <el-option label="local" value="local" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">
          创建
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Search, Refresh } from "@element-plus/icons-vue";
import { getVolumesAPI, createVolumeAPI, removeVolumeAPI } from "@/api/volumes";
import type { VolumeItem } from "@/types/volume";

const loading = ref(false);
const volumes = ref<VolumeItem[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showCreateDialog = ref(false);
const creating = ref(false);
const createForm = ref({ name: "", driver: "local" });

const filteredVolumes = computed(() => {
  if (!searchQuery.value) return volumes.value;
  const query = searchQuery.value.toLowerCase();
  return volumes.value.filter((v) => v.name.toLowerCase().includes(query));
});

const loadVolumes = async () => {
  loading.value = true;
  try {
    const res = await getVolumesAPI();
    volumes.value = res.list || [];
  } catch {
    ElMessage.error("获取卷列表失败");
  } finally {
    loading.value = false;
  }
};

const handleCreate = async () => {
  if (!createForm.value.name) {
    ElMessage.warning("请输入卷名称");
    return;
  }
  creating.value = true;
  try {
    await createVolumeAPI(createForm.value);
    ElMessage.success("卷创建成功");
    showCreateDialog.value = false;
    createForm.value = { name: "", driver: "local" };
    await loadVolumes();
  } catch {
    ElMessage.error("卷创建失败");
  } finally {
    creating.value = false;
  }
};

const handleRemove = async (row: VolumeItem) => {
  try {
    await ElMessageBox.confirm(
      `确定删除卷 "${row.name}" 吗? 此操作不可恢复!`,
      "警告",
      { type: "warning" },
    );
    loadingMap.value[row.name] = true;
    await removeVolumeAPI({ name: row.name });
    ElMessage.success("卷已删除");
    await loadVolumes();
  } catch {
  } finally {
    loadingMap.value[row.name] = false;
  }
};

onMounted(() => {
  loadVolumes();
});
</script>

<style scoped lang="scss">
.volumes-page {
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

.table-toolbar {
  display: flex;
  gap: 12px;
  align-items: center;
}

.no-labels {
  color: #909399;
  font-size: 12px;
}
</style>
