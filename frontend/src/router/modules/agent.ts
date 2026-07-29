const Layout = () => import("@/layout/index.vue");

// 代理商后台菜单结构与管理系统保持一致，使用共享 Layout 组件
export default [
  {
    path: "/agent/redirect",
    component: Layout,
    meta: {
      title: "加载中...",
      showLink: false
    },
    children: [
      {
        path: "/agent/redirect/:path(.*)",
        name: "AgentRedirect",
        component: () => import("@/layout/redirect.vue")
      }
    ]
  },
  {
    path: "/agent",
    name: "AgentHome",
    component: Layout,
    redirect: "/agent/dashboard",
    meta: {
      icon: "ep:home-filled",
      title: "仪表盘",
      rank: -1
    },
    children: [
      {
        path: "/agent/dashboard",
        name: "AgentDashboard",
        component: () => import("@/views/agent/dashboard/index.vue"),
        meta: {
          title: "仪表盘"
        }
      }
    ]
  },
  {
    path: "/agent/card",
    name: "AgentCardManage",
    component: Layout,
    redirect: "/agent/card/list",
    meta: {
      icon: "ep:tickets",
      title: "代理卡密",
      rank: 1
    },
    children: [
      {
        path: "/agent/card/list",
        name: "AgentCardList",
        component: () => import("@/views/agent/cardList/index.vue"),
        meta: {
          title: "卡密列表"
        }
      },
      {
        path: "/agent/card/records",
        name: "AgentCardRecords",
        component: () => import("@/views/agent/cardRecords/index.vue"),
        meta: {
          title: "开卡记录"
        }
      }
    ]
  },
  {
    path: "/agent/subagents",
    name: "AgentSubAgents",
    component: Layout,
    redirect: "/agent/subagents/list",
    meta: {
      icon: "ep:user-filled",
      title: "下级代理",
      rank: 2
    },
    children: [
      {
        path: "/agent/subagents/list",
        name: "AgentSubAgentsList",
        component: () => import("@/views/agent/subagents/index.vue"),
        meta: {
          title: "下级代理列表"
        }
      },
      {
        path: "/agent/subagents/card-records",
        name: "AgentSubAgentCardRecords",
        component: () => import("@/views/agent/subCardRecords/index.vue"),
        meta: {
          title: "下级开卡记录"
        }
      }
    ]
  },
  {
    path: "/agent/accounts",
    name: "AgentAccounts",
    component: Layout,
    redirect: "/agent/members",
    meta: {
      icon: "ep:user",
      title: "账号管理",
      rank: 3
    },
    children: [
      {
        path: "/agent/members",
        name: "AgentMembers",
        component: () => import("@/views/agent/members/index.vue"),
        meta: {
          title: "终端账号"
        }
      },
      {
        path: "/agent/online",
        name: "AgentOnline",
        component: () => import("@/views/agent/online/index.vue"),
        meta: {
          title: "在线管理"
        }
      },
      {
        path: "/agent/blacklist",
        name: "AgentBlacklist",
        component: () => import("@/views/agent/blacklist/index.vue"),
        meta: {
          title: "拉黑管理"
        }
      }
    ]
  },
  {
    path: "/agent/profile",
    name: "AgentProfileManage",
    component: Layout,
    redirect: "/agent/profile/index",
    meta: {
      icon: "ep:setting",
      title: "个人设置",
      rank: 4
    },
    children: [
      {
        path: "/agent/profile/index",
        name: "AgentProfileIndex",
        component: () => import("@/views/agent/profile/index.vue"),
        meta: {
          title: "个人设置"
        }
      }
    ]
  }
] satisfies Array<RouteConfigsTable>;
