const Layout = () => import("@/layout/index.vue");

export default {
  path: "/admin/system",
  name: "System",
  component: Layout,
  redirect: "/admin/system/profile",
  meta: {
    icon: "ep/setting",
    title: "系统管理",
    rank: 10
  },
  children: [
    {
      path: "/admin/system/profile",
      name: "ProfileIndex",
      component: () => import("@/views/admin/system/profile/index.vue"),
      meta: {
        title: "个人资料"
      }
    },
    {
      path: "/admin/system/settings",
      name: "SettingsIndex",
      component: () => import("@/views/admin/system/settings/index.vue"),
      meta: {
        title: "系统设置"
      }
    },
    {
      path: "/admin/system/backup",
      name: "BackupIndex",
      component: () => import("@/views/admin/system/backup/index.vue"),
      meta: {
        title: "数据备份",
        roles: ["super_admin", "admin"]
      }
    },
    {
      path: "/admin/system/portal-navigation",
      name: "PortalNavigationIndex",
      component: () =>
        import("@/views/admin/system/portal-navigation/index.vue"),
      meta: {
        title: "导航设置"
      }
    },
    {
      path: "/admin/system/apikey",
      name: "ApiKeyIndex",
      component: () => import("@/views/admin/apikey/index.vue"),
      meta: {
        title: "密钥管理"
      }
    },
    {
      path: "/admin/system/system-update",
      name: "SystemUpdateIndex",
      component: () => import("@/views/admin/system-update/index.vue"),
      meta: {
        title: "软件更新"
      }
    }
  ]
} satisfies RouteConfigsTable;
