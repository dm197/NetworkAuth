import Axios, {
  type AxiosInstance,
  type AxiosRequestConfig,
  type AxiosError
} from "axios";
import { stringify } from "qs";
import { storageLocal } from "@pureadmin/utils";

/** localStorage 中存储代理商 token 的 key */
export const AGENT_TOKEN_KEY = "agent-token";

/** 代理商后端路由前缀 */
const BASE_PREFIX = "/api/agent";

type AgentResult = {
  code: number;
  msg: string;
  count?: number;
  data?: any;
};

/** 获取代理商 token */
export function getAgentToken(): string {
  return storageLocal().getItem<string>(AGENT_TOKEN_KEY) || "";
}

/** 移除代理商 token */
export function removeAgentToken(): void {
  storageLocal().removeItem(AGENT_TOKEN_KEY);
}

/** 创建独立的 axios 实例，使用代理商 token（不与管理员 token 混淆） */
const agentHttp: AxiosInstance = Axios.create({
  timeout: 10000,
  withCredentials: true,
  headers: {
    Accept: "application/json, text/plain, */*",
    "Content-Type": "application/json",
    "X-Requested-With": "XMLHttpRequest"
  },
  paramsSerializer: {
    serialize: (params: any) => stringify(params, { arrayFormat: "repeat" })
  }
});

/** 请求拦截：注入代理商 Authorization */
agentHttp.interceptors.request.use(
  config => {
    const token = getAgentToken();
    if (token) {
      config.headers = config.headers || {};
      config.headers["Authorization"] = "Bearer " + token;
    }
    return config;
  },
  error => Promise.reject(error)
);

/** 响应拦截：统一返回 data，处理 401 失效 */
agentHttp.interceptors.response.use(
  response => response.data,
  (error: AxiosError) => {
    if (error.response && error.response.status === 401) {
      // 代理商 token 失效，清理并跳转登录页
      removeAgentToken();
      storageLocal().removeItem("agent-info");
      if (!window.location.hash.includes("/agent/login")) {
        window.location.hash = "/agent/login";
      }
      return Promise.reject(error);
    }
    // 后端业务错误（400等）返回的 JSON 体含 code/msg，
    // 这里把 response.data 透传给业务层，避免 axios 抛网络异常
    if (error.response && error.response.data) {
      return Promise.resolve(error.response.data);
    }
    return Promise.reject(error);
  }
);

/** 通用请求方法 */
function request<T>(
  method: "get" | "post" | "put" | "delete" | "patch",
  url: string,
  param?: AxiosRequestConfig
): Promise<T> {
  return agentHttp.request({ method, url, ...param }) as unknown as Promise<T>;
}

/** 代理商登录 */
export const agentLogin = (data: {
  username: string;
  password: string;
  captcha?: string;
  captcha_token?: string;
}) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/login`, { data });
};

/** 代理商退出 */
export const agentLogout = () => {
  return request<AgentResult>("post", `${BASE_PREFIX}/logout`);
};

/** 代理商个人信息 */
export const getAgentProfile = () => {
  return request<AgentResult>("get", `${BASE_PREFIX}/profile`);
};

/** 代理商可用应用列表 */
export const getAgentApps = () => {
  return request<AgentResult>("get", `${BASE_PREFIX}/apps`);
};

/** 修改代理商密码 */
export const changeAgentPassword = (data: {
  old_password: string;
  new_password: string;
}) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/change_password`, {
    data
  });
};

/** 仪表盘统计 */
export const getAgentDashboard = () => {
  return request<AgentResult>("get", `${BASE_PREFIX}/dashboard/stats`);
};

/** 下级代理列表 */
export const getSubAgentList = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/subagent/list`, {
    params
  });
};

/** 创建下级代理 */
export const createSubAgent = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/create`, {
    data
  });
};

/** 下级充值 */
export const rechargeSubAgent = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/recharge`, {
    data
  });
};

/** 获取下级代理各应用余额 */
export const getSubAgentBalances = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/subagent/balances`, {
    params
  });
};

/** 下级卡密配置列表 */
export const getSubAgentCardConfigs = (params?: object) => {
  return request<AgentResult>(
    "get",
    `${BASE_PREFIX}/subagent/card_config/list`,
    { params }
  );
};

/** 保存下级卡密配置 */
export const saveSubAgentCardConfig = (data?: object) => {
  return request<AgentResult>(
    "post",
    `${BASE_PREFIX}/subagent/card_config/save`,
    { data }
  );
};

/** 下级权限列表 */
export const getSubAgentPermissions = (params?: object) => {
  return request<AgentResult>(
    "get",
    `${BASE_PREFIX}/subagent/permission/list`,
    { params }
  );
};

/** 保存下级权限 */
export const saveSubAgentPermissions = (data?: object) => {
  return request<AgentResult>(
    "post",
    `${BASE_PREFIX}/subagent/permission/save`,
    { data }
  );
};

/** 开卡记录 */
export const getAgentCardRecords = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/card_records`, {
    params
  });
};

/** 充值记录 */
export const getAgentRechargeRecords = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/recharge_records`, {
    params
  });
};

/** 代理卡密列表 */
export const getAgentCards = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/cards/list`, { params });
};

/** 代理卡密套餐（已启用的） */
export const getAgentCardPackages = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/cards/packages`, {
    params
  });
};

/** 代理批量制卡（扣余额） */
export const agentCreateCards = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/create`, { data });
};

/** 代理导出卡密 */
export const agentExportCards = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/export`, { data });
};

/** 代理冻结卡密 */
export const agentFreezeCards = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/freeze`, { data });
};

/** 代理解冻卡密 */
export const agentUnfreezeCards = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/unfreeze`, { data });
};

/** 代理批量删除卡密 */
export const agentBatchDeleteCards = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/batch_delete`, {
    data
  });
};

/** 代理按批次删除卡密 */
export const agentDeleteCardsByBatch = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/cards/delete_batch`, {
    data
  });
};

/** 下级开卡记录 */
export const getSubAgentCardRecords = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/subagent/card_records`, {
    params
  });
};

/** 编辑下级代理（修改所属应用） */
export const editSubAgent = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/edit`, { data });
};

/** 重置下级代理密码 */
export const resetSubAgentPassword = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/reset_password`, {
    data
  });
};

/** 修改下级代理备注 */
export const updateSubAgentRemark = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/update_remark`, {
    data
  });
};

/** 启用/禁用下级代理 */
export const setSubAgentStatus = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/set_status`, {
    data
  });
};

/** 删除下级代理 */
export const deleteSubAgent = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/subagent/delete`, { data });
};

// ==================== 账号管理 ====================

/** 终端账号列表 */
export const getAgentMembers = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/member/list`, { params });
};

/** 设置账号状态 */
export const setAgentMemberStatus = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/set_status`, { data });
};

/** 充值时长 */
export const rechargeAgentMember = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/recharge`, { data });
};

/** 扣减时长 */
export const deductAgentMember = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/deduct`, { data });
};

/** 重置密码 */
export const resetAgentMemberPassword = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/reset_password`, { data });
};

/** 更新备注 */
export const updateAgentMemberRemark = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/update_remark`, { data });
};

/** 清空绑定 */
export const clearAgentMemberBindings = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/clear_bindings`, { data });
};

/** 踢下线 */
export const kickAgentMemberSession = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/kick`, { data });
};

// ==================== 在线管理 ====================

/** 在线会话列表 */
export const getAgentOnlineSessions = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/online/list`, { params });
};

/** 从在线会话拉黑 */
export const agentBlacklistSession = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/online/blacklist`, { data });
};

// ==================== 拉黑管理 ====================

/** 黑名单列表 */
export const getAgentBlacklist = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/blacklist/list`, { params });
};

/** 新增黑名单 */
export const addAgentBlacklist = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/blacklist/add`, { data });
};

/** 批量移除黑名单 */
export const deleteAgentBlacklist = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/blacklist/delete`, { data });
};

// ==================== 账号管理（扩展） ====================

/** 创建终端账号 */
export const createAgentMember = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/create`, { data });
};

/** 查询绑定列表 */
export const getAgentMemberBindings = (params?: object) => {
  return request<AgentResult>("get", `${BASE_PREFIX}/member/bindings`, { params });
};

/** 拉黑账号 */
export const blacklistAgentMember = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/blacklist`, { data });
};

/** 批量加时 */
export const batchRechargeAgentMembers = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/batch_recharge`, { data });
};

/** 批量删除 */
export const batchDeleteAgentMembers = (data?: object) => {
  return request<AgentResult>("post", `${BASE_PREFIX}/member/batch_delete`, { data });
};
