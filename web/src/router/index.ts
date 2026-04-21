import {
  type RouteRecordRaw,
  createRouter,
  createWebHistory,
} from "vue-router";
import { setupRouterGuards } from "./guards";

const routes: Array<RouteRecordRaw> = [
  {
    path: "/",
    name: "Login",
    component: () => import("@/views/Login/LoginPage.vue"),
    meta: { title: "登录", hidden: true },
  },
  {
    path: "/register",
    name: "Register",
    component: () => import("@/views/Login/RegisterPage.vue"),
    meta: { title: "注册", hidden: true },
  },
  {
    path: "/logout",
    name: "Logout",
    redirect: "/",
    meta: { title: "退出登录", hidden: true },
  },
  {
    path: "/admin",
    name: "Admin",
    component: () => import("@/layouts/MainLayout.vue"),
    meta: { title: "控制台" },
    children: [
      {
        path: "",
        name: "Dashboard",
        component: () => import("@/views/admin/Dashboard/Dashboard.vue"),
        meta: { title: "首页概览", hideFooter: false },
      },
      {
        path: "containers",
        name: "Containers",
        component: () => import("@/views/admin/containers/Containers.vue"),
        meta: { title: "容器管理" },
      },
      {
        path: "images",
        name: "Images",
        component: () => import("@/views/admin/images/Images.vue"),
        meta: { title: "镜像管理" },
      },
      {
        path: "volumes",
        name: "Volumes",
        component: () => import("@/views/admin/volumes/Volumes.vue"),
        meta: { title: "卷管理" },
      },
      {
        path: "networks",
        name: "Networks",
        component: () => import("@/views/admin/networks/Networks.vue"),
        meta: { title: "网络管理" },
      },
      {
        path: "compose",
        name: "Compose",
        component: () => import("@/views/admin/compose/Compose.vue"),
        meta: { title: "项目编排" },
      },
      {
        path: "registries",
        name: "Registries",
        component: () => import("@/views/admin/registries/Registries.vue"),
        meta: { title: "镜像仓库" },
      },
      {
        path: "system",
        name: "System",
        component: () => import("@/views/admin/system/System.vue"),
        meta: { title: "系统信息" },
      },
      {
        path: "settings",
        name: "Settings",
        component: () => import("@/views/admin/settings/index.vue"),
        meta: { title: "系统设置" },
        children: [
          {
            path: "",
            name: "SettingsIndex",
            redirect: "user",
          },
          {
            path: "user",
            name: "SettingsUser",
            component: () => import("@/views/admin/settings/pages/User.vue"),
            meta: { title: "用户管理" },
          },
          {
            path: "totp",
            name: "SettingsTotp",
            component: () => import("@/views/admin/settings/pages/Totp.vue"),
            meta: { title: "两步验证" },
          },
        ],
      },
    ],
  },

  {
    path: "/403",
    name: "Forbidden",
    component: () => import("@/views/Error/403Page.vue"),
    meta: { title: "无权限", hidden: true },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "NotFound",
    component: () => import("@/views/Error/404Page.vue"),
    meta: { title: "页面不存在", hidden: true },
  },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
});

setupRouterGuards(router);

export default router;
