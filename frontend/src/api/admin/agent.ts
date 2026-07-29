import { http } from "@/utils/http";

type Result = {
  code: number;
  msg: string;
  count?: number;
  data?: any;
};

/** 代理列表（支持 app_uuid/search 筛选 + 分页） */
export const getAgentList = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/list", { params });
};

/** 开通代理（参数 username/password/app_uuids/remark） */
export const createAgent = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/create", { data });
};

/** 设置代理状态（参数 id/status） */
export const setAgentStatus = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/set_status", { data });
};

/** 删除代理（参数 id） */
export const deleteAgent = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/delete", { data });
};

/** 代理充值/扣款（参数 id/type/amount/app_uuids/remark） */
export const rechargeAgent = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/recharge", { data });
};

/** 获取代理各应用余额（参数 agent_id） */
export const getAgentBalances = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/balances", { params });
};

/** 重置代理密码（参数 id/password） */
export const resetAgentPassword = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/reset_password", {
    data
  });
};

/** 更新代理备注（参数 id/remark） */
export const updateAgentRemark = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/update_remark", {
    data
  });
};

/** 更新代理所属应用（参数 id/app_uuids 逗号分隔） */
export const updateAgentApps = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/update_apps", {
    data
  });
};

/** 代理卡密配置列表（参数 agent_id/app_uuid） */
export const getAgentCardConfigs = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/card_config/list", {
    params
  });
};

/** 保存代理卡密配置（参数 agent_id/configs[]） */
export const saveAgentCardConfig = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/card_config/save", {
    data
  });
};

/** 代理权限列表（参数 agent_id） */
export const getAgentPermissions = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/permission/list", {
    params
  });
};

/** 保存代理权限（参数 agent_id/perms{}） */
export const saveAgentPermissions = (data?: object) => {
  return http.request<Result>("post", "/api/admin/agent/permission/save", {
    data
  });
};

/** 代理开卡记录（参数 page/limit/app_uuid/agent_uuid） */
export const getAgentCardRecords = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/card_records", {
    params
  });
};

/** 代理充值记录（参数 page/limit/agent_id） */
export const getAgentRechargeRecords = (params?: object) => {
  return http.request<Result>("get", "/api/admin/agent/recharge_records", {
    params
  });
};
