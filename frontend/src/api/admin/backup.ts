import { http } from "@/utils/http";

const base = "/api/admin/backup";

export type BackupResult = {
  code: number;
  msg: string;
  data?: any;
};

export type BackupFile = {
  filename: string;
  size: number;
  createdAt: string;
};

/** 获取备份列表 */
export const getBackupList = () => {
  return http.request<BackupResult>("get", `${base}/list`);
};

/** 创建数据库备份 */
export const createBackup = () => {
  return http.request<BackupResult>("post", `${base}/create`);
};

/** 从备份文件恢复数据库 */
export const restoreBackup = (filename: string) => {
  return http.request<BackupResult>("post", `${base}/restore`, {
    data: { filename }
  });
};

/** 删除备份文件 */
export const deleteBackup = (filename: string) => {
  return http.request<BackupResult>("post", `${base}/delete`, {
    data: { filename }
  });
};

/** 获取备份文件下载 URL */
export const getBackupDownloadUrl = (filename: string) => {
  return `${base}/download?filename=${encodeURIComponent(filename)}`;
};
