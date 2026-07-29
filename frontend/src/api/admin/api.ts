import { http } from "@/utils/http";

export type ApiResult = {
  code: number;
  msg: string;
  data?: any;
};

/** 获取接口列表（全局接口，不再按应用筛选） */
export const getApiList = (params?: object) => {
  return http.request<ApiResult>("get", "/api/admin/apis/list", { params });
};

/** 获取接口类型 */
export const getApiTypes = () => {
  return http.request<ApiResult>("get", "/api/admin/apis/types");
};

/** 更新接口状态（启用/禁用） */
export const updateApiStatus = (data?: object) => {
  return http.request<ApiResult>("post", "/api/admin/apis/update_status", {
    data
  });
};

/** 导出指定应用的对接密钥（应用密钥 + 加密密钥 + 接口列表） */
export const exportApiKeys = (params: { app_uuid: string }) => {
  return http.request<ApiResult>("get", "/api/admin/apis/export", { params });
};
