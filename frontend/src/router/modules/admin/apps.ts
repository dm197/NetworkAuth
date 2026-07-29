const Layout = () => import("@/layout/index.vue");

// 后台业务菜单分为三组：应用管理 / 卡密管理 / 账号管理，紧随仪表盘(rank 0)之后。
export default [
  {
    path: "/admin/app",
    name: "AppManage",
    component: Layout,
    redirect: "/admin/apps/index",
    meta: {
      icon: "ep:grid",
      title: "应用管理",
      rank: 1
    },
    children: [
      {
        path: "/admin/apps/index",
        name: "AppsIndex",
        component: () => import("@/views/admin/application/apps/index.vue"),
        meta: {
          title: "应用程序"
        }
      },
      {
        path: "/admin/apis/index",
        name: "ApisIndex",
        component: () => import("@/views/admin/application/apis/index.vue"),
        meta: {
          title: "接口设置"
        }
      },
      {
        path: "/admin/variables/index",
        name: "VariablesIndex",
        component: () =>
          import("@/views/admin/application/variables/index.vue"),
        meta: {
          title: "远程变量"
        }
      },
      {
        path: "/admin/functions/index",
        name: "FunctionsIndex",
        component: () =>
          import("@/views/admin/application/functions/index.vue"),
        meta: {
          title: "远程函数"
        }
      }
    ]
  },
  {
    path: "/admin/card",
    name: "CardManage",
    component: Layout,
    redirect: "/admin/cards/index",
    meta: {
      icon: "ep:tickets",
      title: "卡密管理",
      rank: 2
    },
    children: [
      {
        path: "/admin/cards/index",
        name: "CardsIndex",
        component: () => import("@/views/admin/application/cards/index.vue"),
        meta: {
          title: "卡密列表"
        }
      },
      {
        path: "/admin/cards/packages",
        name: "PackagesIndex",
        component: () => import("@/views/admin/application/packages/index.vue"),
        meta: {
          title: "卡密类型"
        }
      }
    ]
  },
  {
    path: "/admin/agent",
    name: "AgentManage",
    component: Layout,
    redirect: "/admin/agents/index",
    meta: {
      icon: "ep:connection",
      title: "代理管理",
      rank: 2.5
    },
    children: [
      {
        path: "/admin/agents/index",
        name: "AgentsIndex",
        component: () => import("@/views/admin/application/agents/index.vue"),
        meta: {
          title: "代理列表"
        }
      },
      {
        path: "/admin/agents/records",
        name: "AgentRecordsIndex",
        component: () =>
          import("@/views/admin/application/agents/cardRecords.vue"),
        meta: {
          title: "开卡记录"
        }
      }
    ]
  },
  {
    path: "/admin/account",
    name: "AccountManage",
    component: Layout,
    redirect: "/admin/members/index",
    meta: {
      icon: "ep:user",
      title: "账号管理",
      rank: 3
    },
    children: [
      {
        path: "/admin/members/index",
        name: "MembersIndex",
        component: () => import("@/views/admin/application/members/index.vue"),
        meta: {
          title: "终端账号"
        }
      },
      {
        path: "/admin/online/index",
        name: "OnlineManageIndex",
        component: () => import("@/views/admin/online/index.vue"),
        meta: {
          title: "在线管理"
        }
      },
      {
        path: "/admin/blacklist/index",
        name: "BlacklistIndex",
        component: () => import("@/views/admin/blacklist/index.vue"),
        meta: {
          title: "拉黑管理"
        }
      }
    ]
  }
] satisfies Array<RouteConfigsTable>;
