<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="networks-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>网络管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            创建网络
          </el-button>
        </div>
      </template>

      <div class="table-toolbar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索网络名称"
          clearable
          style="width: 300px"
          @clear="loadNetworks"
          @keyup.enter="loadNetworks"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="loadNetworks">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table
        :data="filteredNetworks"
        v-loading="loading"
        stripe
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="name" label="网络名称" min-width="150" />
        <el-table-column prop="id" label="网络ID" min-width="150">
          <template #default="{ row }">
            <span class="network-id">{{ row.id.substring(0, 12) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="driver" label="驱动类型" width="120" />
        <el-table-column prop="scope" label="作用域" width="120" />
        <el-table-column prop="subnet" label="子网" width="160" />
        <el-table-column prop="gateway" label="网关" width="160" />
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              type="danger"
              size="small"
              @click="handleRemove(row)"
              :loading="loadingMap[row.id]"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="创建网络" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="网络名称" required>
          <el-input v-model="createForm.name" placeholder="输入网络名称" />
        </el-form-item>
        <el-form-item label="驱动类型">
          <el-select
            v-model="createForm.driver"
            placeholder="选择驱动类型"
            style="width: 100%"
          >
            <el-option label="bridge" value="bridge" />
            <el-option label="host" value="host" />
            <el-option label="overlay" value="overlay" />
            <el-option label="macvlan" value="macvlan" />
          </el-select>
        </el-form-item>
        <el-form-item label="子网">
          <el-input
            v-model="createForm.subnet"
            placeholder="例如: 172.20.0.0/16"
          />
        </el-form-item>
        <el-form-item label="网关">
          <el-input
            v-model="createForm.gateway"
            placeholder="例如: 172.20.0.1"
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
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Search, Refresh } from "@element-plus/icons-vue";
import {
  getNetworksAPI,
  createNetworkAPI,
  removeNetworkAPI,
} from "@/api/networks";
import type { NetworkItem } from "@/types/network";

const loading = ref(false);
const networks = ref<NetworkItem[]>([]);
const searchQuery = ref("");
const loadingMap = ref<Record<string, boolean>>({});

const showCreateDialog = ref(false);
const creating = ref(false);
const createForm = ref({ name: "", driver: "bridge", subnet: "", gateway: "" });

const filteredNetworks = computed(() => {
  if (!searchQuery.value) return networks.value;
  const query = searchQuery.value.toLowerCase();
  return networks.value.filter((n) => n.name.toLowerCase().includes(query));
});

const loadNetworks = async () => {
  loading.value = true;
  try {
    const res = await getNetworksAPI();
    networks.value = res.list || [];
  } catch {
    ElMessage.error("获取网络列表失败");
  } finally {
    loading.value = false;
  }
};

const handleCreate = async () => {
  if (!createForm.value.name) {
    ElMessage.warning("请输入网络名称");
    return;
  }
  creating.value = true;
  try {
    const data = { ...createForm.value };
    if (!data.subnet) Reflect.deleteProperty(data, "subnet");
    if (!data.gateway) Reflect.deleteProperty(data, "gateway");
    await createNetworkAPI(data);
    ElMessage.success("网络创建成功");
    showCreateDialog.value = false;
    createForm.value = { name: "", driver: "bridge", subnet: "", gateway: "" };
    await loadNetworks();
  } catch {
    ElMessage.error("网络创建失败");
  } finally {
    creating.value = false;
  }
};

const handleRemove = async (row: NetworkItem) => {
  try {
    await ElMessageBox.confirm(
      `确定删除网络 "${row.name}" 吗? 此操作不可恢复!`,
      "警告",
      { type: "warning" },
    );
    loadingMap.value[row.id] = true;
    await removeNetworkAPI({ id: row.id });
    ElMessage.success("网络已删除");
    await loadNetworks();
  } catch {
  } finally {
    loadingMap.value[row.id] = false;
  }
};

onMounted(() => {
  loadNetworks();
});
</script>

<style scoped lang="scss">
.networks-page {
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

.network-id {
  font-family: "Courier New", monospace;
  font-size: 12px;
  color: #909399;
}
</style>
