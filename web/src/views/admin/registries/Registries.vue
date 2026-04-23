<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="registry-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>镜像仓库管理</span>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="已登录仓库" name="logged">
          <div class="table-toolbar">
            <el-button
              type="danger"
              @click="handleBatchLogout"
              :loading="logging"
              :disabled="selectedRegistries.length === 0"
            >
              <el-icon><SwitchButton /></el-icon>
              批量登出 ({{ selectedRegistries.length }})
            </el-button>
            <el-button @click="loadLoggedIn">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
          <el-table
            :data="loggedInRegistries"
            v-loading="loadingLogged"
            stripe
            style="width: 100%; margin-top: 16px"
            @selection-change="handleSelectionChange"
          >
            <el-table-column type="selection" width="55" fixed="left" />
            <el-table-column label="仓库地址" min-width="200">
              <template #default="{ row }">
                {{ row }}
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="镜像加速器" name="mirrors">
          <div class="table-toolbar">
            <el-button type="primary" @click="showAddMirrorDialog = true">
              <el-icon><Plus /></el-icon>
              添加加速器
            </el-button>
            <el-button @click="loadMirrors">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
          <el-table
            :data="mirrors"
            v-loading="loadingMirrors"
            stripe
            style="width: 100%; margin-top: 16px"
          >
            <el-table-column prop="url" label="仓库地址" min-width="200" />
            <el-table-column label="类型" width="100">
              <template #default="{ row }">
                <el-tag
                  :type="row.insecure ? 'warning' : 'success'"
                  size="small"
                >
                  {{ row.insecure ? "HTTP" : "HTTPS" }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button
                  type="danger"
                  size="small"
                  @click="handleRemoveMirror(row.url)"
                >
                  删除
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="登录仓库" name="login">
          <el-form
            :model="loginForm"
            label-width="120px"
            style="max-width: 500px; margin-top: 20px"
          >
            <el-form-item label="仓库地址" required>
              <el-input
                v-model="loginForm.server_address"
                placeholder="例如: docker.io 或 registry.example.com"
              />
            </el-form-item>
            <el-form-item label="用户名" required>
              <el-input v-model="loginForm.username" placeholder="输入用户名" />
            </el-form-item>
            <el-form-item label="密码" required>
              <el-input
                v-model="loginForm.password"
                type="password"
                placeholder="输入密码"
                show-password
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleLogin" :loading="logging">
                登录
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <el-dialog
      v-model="showAddMirrorDialog"
      title="添加镜像加速器"
      width="500px"
    >
      <el-form :model="mirrorForm" label-width="120px">
        <el-form-item label="加速器地址" required>
          <el-input
            v-model="mirrorForm.url"
            placeholder="例如: https://mirror.ccs.tencentyun.com"
          />
        </el-form-item>
        <el-form-item label="仓库类型">
          <el-radio-group v-model="mirrorForm.insecure">
            <el-radio :label="false">HTTPS</el-radio>
            <el-radio :label="true">HTTP</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddMirrorDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleAddMirror"
          :loading="addingMirror"
        >
          添加
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Plus, Refresh, SwitchButton } from "@element-plus/icons-vue";
import {
  getLoggedInRegistriesAPI,
  loginRegistryAPI,
  logoutRegistryAPI,
  getRegistryMirrorsAPI,
  addRegistryMirrorsAPI,
  removeRegistryMirrorAPI,
} from "@/api/registry";

const activeTab = ref("logged");

const loadingLogged = ref(false);
const loggedInRegistries = ref<string[]>([]);
const selectedRegistries = ref<string[]>([]);

const loadingMirrors = ref(false);
const mirrors = ref<{ url: string; insecure: boolean }[]>([]);

const showAddMirrorDialog = ref(false);
const addingMirror = ref(false);
const mirrorForm = ref({ url: "", insecure: false });

const logging = ref(false);
const loginForm = ref({
  server_address: "",
  username: "",
  password: "",
});

const loadLoggedIn = async () => {
  loadingLogged.value = true;
  try {
    const res = await getLoggedInRegistriesAPI();
    loggedInRegistries.value = res.list || [];
  } catch {
    ElMessage.error("获取已登录仓库失败");
  } finally {
    loadingLogged.value = false;
  }
};

const loadMirrors = async () => {
  loadingMirrors.value = true;
  try {
    const res = await getRegistryMirrorsAPI();
    mirrors.value = res.list || [];
  } catch {
    ElMessage.error("获取镜像加速器失败");
  } finally {
    loadingMirrors.value = false;
  }
};

const handleLogin = async () => {
  if (
    !loginForm.value.server_address ||
    !loginForm.value.username ||
    !loginForm.value.password
  ) {
    ElMessage.warning("请填写完整的登录信息");
    return;
  }
  logging.value = true;
  try {
    await loginRegistryAPI(loginForm.value);
    ElMessage.success("登录成功");
    loginForm.value = { server_address: "", username: "", password: "" };
    await loadLoggedIn();
  } catch {
    ElMessage.error("登录失败");
  } finally {
    logging.value = false;
  }
};

const handleLogout = async (serverAddress: string) => {
  try {
    await ElMessageBox.confirm(`确定从 "${serverAddress}" 登出吗?`, "提示");
    await logoutRegistryAPI({ server_address: serverAddress });
    ElMessage.success("登出成功");
    await loadLoggedIn();
  } catch {}
};

const handleSelectionChange = (selection: string[]) => {
  selectedRegistries.value = selection;
};

const handleBatchLogout = async () => {
  if (selectedRegistries.value.length === 0) {
    ElMessage.warning("请先选择要登出的仓库");
    return;
  }
  try {
    await ElMessageBox.confirm(
      `确定从 ${selectedRegistries.value.length} 个仓库登出吗?`,
      "提示",
    );
    logging.value = true;
    for (const addr of selectedRegistries.value) {
      await logoutRegistryAPI({ server_address: addr });
    }
    ElMessage.success("批量登出成功");
    selectedRegistries.value = [];
    await loadLoggedIn();
  } catch {
    ElMessage.error("批量登出失败");
  } finally {
    logging.value = false;
  }
};

const handleAddMirror = async () => {
  if (!mirrorForm.value.url) {
    ElMessage.warning("请输入加速器地址");
    return;
  }
  addingMirror.value = true;
  try {
    await addRegistryMirrorsAPI({
      mirrors: [mirrorForm.value.url],
      insecure: mirrorForm.value.insecure,
    });
    ElMessage.success("添加成功");
    showAddMirrorDialog.value = false;
    mirrorForm.value = { url: "", insecure: false };
    await loadMirrors();
  } catch {
    ElMessage.error("添加失败");
  } finally {
    addingMirror.value = false;
  }
};

const handleRemoveMirror = async (url: string) => {
  try {
    await ElMessageBox.confirm(`确定删除加速器 "${url}" 吗?`, "提示");
    await removeRegistryMirrorAPI({ mirror: url });
    ElMessage.success("删除成功");
    await loadMirrors();
  } catch {}
};

onMounted(() => {
  loadLoggedIn();
});
</script>

<style scoped lang="scss">
.registry-page {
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
</style>
