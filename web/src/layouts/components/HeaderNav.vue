<template>
  <div class="header-nav">
    <div class="header-left">
      <div class="menu-toggle" @click="toggleSidebar">
        <el-icon>
          <Expand v-if="isSidebarCollapsed" />
          <Fold v-else />
        </el-icon>
      </div>
      <div class="page-title">{{ pageTitle }}</div>
    </div>

    <div class="header-right">
      <slot name="actions">
        <UserMenu />
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { Fold, Expand } from "@element-plus/icons-vue";
import UserMenu from "@/components/common/UserMenu.vue";

interface Props {
  isSidebarCollapsed?: boolean;
}

withDefaults(defineProps<Props>(), {
  isSidebarCollapsed: false,
});

const emit = defineEmits<{
  (e: "toggle-sidebar"): void;
}>();

const route = useRoute();

const pageTitle = computed(() => {
  return (route.meta?.title as string) || "DockPad";
});

const toggleSidebar = () => {
  emit("toggle-sidebar");
};
</script>

<style scoped lang="scss">
.header-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 38px;
  background-color: #121213;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

  .header-left {
    display: flex;
    align-items: center;
    gap: 16px;

    .menu-toggle {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 40px;
      height: 40px;
      cursor: pointer;
      transition: background-color 0.2s;
      border-radius: 4px;
      color: #ffffff;

      &:hover {
        background-color: #181818;
      }
    }

    .page-title {
      font-size: 14px;
      color: #ffffff;
      font-weight: 500;
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 16px;
  }
}
</style>
