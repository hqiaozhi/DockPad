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
        path: "practice",
        name: "Practice",
        component: () => import("@/views/admin/practice/Practice.vue"),
        meta: { title: "练习" },
      },
      {
        path: "practice/:id",
        name: "PracticeSession",
        component: () => import("@/views/admin/practice/PracticeSession.vue"),
        meta: { title: "练习中" },
      },
      {
        path: "favorites",
        name: "Favorites",
        component: () => import("@/views/admin/favorites/Favorites.vue"),
        meta: { title: "我的收藏" },
      },
      {
        path: "wrong-questions",
        name: "WrongQuestions",
        component: () =>
          import("@/views/admin/wrong-questions/WrongQuestions.vue"),
        meta: { title: "错题本" },
      },
      {
        path: "records",
        name: "PracticeRecords",
        component: () => import("@/views/admin/practice/Records.vue"),
        meta: { title: "练习记录" },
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
          {
            path: "categories",
            name: "Categories",
            component: () => import("@/views/admin/categories/Categories.vue"),
            meta: { title: "分类管理" },
          },
          {
            path: "question-banks",
            name: "QuestionBanks",
            component: () =>
              import("@/views/admin/question-banks/QuestionBanks.vue"),
            meta: { title: "题库管理" },
          },
          {
            path: "question-banks/:id",
            name: "QuestionBankDetail",
            component: () =>
              import("@/views/admin/question-banks/QuestionBankDetail.vue"),
            meta: { title: "题库详情" },
          },
          {
            path: "questions",
            name: "Questions",
            component: () => import("@/views/admin/questions/Questions.vue"),
            meta: { title: "题目管理" },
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
