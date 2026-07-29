import { defineStore } from "pinia";
import { store, router, storageLocal } from "../utils";
import {
  agentLogin,
  agentLogout,
  getAgentProfile,
  AGENT_TOKEN_KEY
} from "@/api/agent";
import { usePermissionStoreHook } from "@/store/modules/permission";
import { useMultiTagsStoreHook } from "@/store/modules/multiTags";
import { agentRouterArrays } from "@/layout/types";

export interface AgentInfo {
  id: number;
  uuid: string;
  username: string;
  balance: number;
  level: number;
  app_uuids?: string;
  parent_id?: number;
  status?: number;
  remark?: string;
  created_at?: string;
  [key: string]: any;
}

const AGENT_INFO_KEY = "agent-info";

export const useAgentStore = defineStore("pure-agent", {
  state: () => ({
    /** 代理商 token */
    token: storageLocal().getItem<string>(AGENT_TOKEN_KEY) || "",
    /** 代理商信息 */
    agentInfo:
      storageLocal().getItem<AgentInfo>(AGENT_INFO_KEY) ||
      ({
        id: 0,
        uuid: "",
        username: "",
        balance: 0,
        level: 0
      } as AgentInfo)
  }),
  actions: {
    /** 存储 token */
    SET_TOKEN(token: string) {
      this.token = token;
      storageLocal().setItem(AGENT_TOKEN_KEY, token);
    },
    /** 存储代理商信息 */
    SET_AGENT_INFO(info: AgentInfo) {
      this.agentInfo = info;
      storageLocal().setItem(AGENT_INFO_KEY, info);
    },
    /** 登录 */
    async loginAgent(
      username: string,
      password: string,
      captcha?: string,
      captcha_token?: string
    ) {
      const res = await agentLogin({ username, password, captcha, captcha_token });
      if (res.code === 0 && res.data?.token) {
        this.SET_TOKEN(res.data.token);
        if (res.data.agent) {
          this.SET_AGENT_INFO(res.data.agent);
        }
        // 填充静态路由菜单（代理商无动态路由，传空数组即可）
        usePermissionStoreHook().handleWholeMenus([]);
        // 重置标签页为代理商首页（避免残留管理员的 /admin/dashboard 标签）
        useMultiTagsStoreHook().handleTags("equal", [...agentRouterArrays]);
        return res;
      }
      throw new Error(res.msg || "登录失败");
    },
    /** 加载个人信息 */
    async loadProfile() {
      const res = await getAgentProfile();
      if (res.code === 0 && res.data) {
        this.SET_AGENT_INFO(res.data);
      }
      return res;
    },
    /** 退出登录 */
    async logoutAgent() {
      try {
        await agentLogout();
      } catch {
        // 忽略退出接口异常
      }
      this.token = "";
      this.agentInfo = {
        id: 0,
        uuid: "",
        username: "",
        balance: 0,
        level: 0
      } as AgentInfo;
      storageLocal().removeItem(AGENT_TOKEN_KEY);
      storageLocal().removeItem(AGENT_INFO_KEY);
      // 清空菜单和标签页
      usePermissionStoreHook().clearAllCachePage();
      useMultiTagsStoreHook().handleTags("equal", [...agentRouterArrays]);
      router.push("/agent/login");
    }
  }
});

export function useAgentStoreHook() {
  return useAgentStore(store);
}
