<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  getBackupList,
  createBackup,
  restoreBackup,
  deleteBackup,
  getBackupDownloadUrl,
  type BackupFile
} from "@/api/admin/backup";
import { useUserStoreHook } from "@/store/modules/user";
import { http } from "@/utils/http";

defineOptions({
  name: "BackupManage"
});

const loading = ref(false);
const creating = ref(false);
const dataList = ref<BackupFile[]>([]);

const isSuperAdmin = computed(() =>
  useUserStoreHook().roles.includes("super_admin")
);

/** 格式化文件大小 */
const formatSize = (bytes: number) => {
  if (!bytes || bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
};

/** 获取备份列表 */
const fetchList = async () => {
  loading.value = true;
  try {
    const res = await getBackupList();
    if (res.code === 0) {
      dataList.value = res.data?.list || [];
    } else {
      ElMessage.error(res.msg || "获取备份列表失败");
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "获取备份列表失败");
  } finally {
    loading.value = false;
  }
};

/** 创建备份 */
const handleCreate = async () => {
  try {
    await ElMessageBox.confirm(
      "将创建当前数据库的完整备份，是否继续？",
      "创建备份",
      {
        confirmButtonText: "确认备份",
        cancelButtonText: "取消",
        type: "info"
      }
    );
  } catch {
    return;
  }
  creating.value = true;
  try {
    const res = await createBackup();
    if (res.code === 0) {
      ElMessage.success("备份成功");
      fetchList();
    } else {
      ElMessage.error(res.msg || "备份失败");
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "备份失败");
  } finally {
    creating.value = false;
  }
};

/** 下载备份 */
const handleDownload = async (row: BackupFile) => {
  try {
    const res = await http.request<any>("get", getBackupDownloadUrl(row.filename), {
      responseType: "blob"
    });
    const blob = new Blob([res]);
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = row.filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    window.URL.revokeObjectURL(url);
    ElMessage.success("下载已开始");
  } catch (error: any) {
    ElMessage.error("下载失败");
  }
};

/** 恢复数据库 */
const handleRestore = async (row: BackupFile) => {
  try {
    await ElMessageBox.confirm(
      `确定要从备份文件「${row.filename}」恢复数据库吗？此操作将覆盖当前数据库。`,
      "危险操作：数据库恢复",
      {
        confirmButtonText: "确认恢复",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonClass: "el-button--danger"
      }
    );
  } catch {
    return;
  }
  try {
    const res = await restoreBackup(row.filename);
    if (res.code === 0) {
      ElMessageBox.alert(
        "数据库恢复成功！数据已重新加载。",
        "恢复成功",
        {
          confirmButtonText: "知道了",
          type: "success"
        }
      );
      fetchList();
    } else {
      ElMessage.error(res.msg || "恢复失败");
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "恢复失败");
  }
};

/** 删除备份 */
const handleDelete = async (row: BackupFile) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除备份文件「${row.filename}」吗？此操作不可撤销。`,
      "删除备份",
      {
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
        type: "warning"
      }
    );
  } catch {
    return;
  }
  try {
    const res = await deleteBackup(row.filename);
    if (res.code === 0) {
      ElMessage.success("删除成功");
      fetchList();
    } else {
      ElMessage.error(res.msg || "删除失败");
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "删除失败");
  }
};

onMounted(() => {
  fetchList();
});
</script>

<template>
  <div class="main">
    <el-card shadow="never">
      <template #header>
        <div class="flex items-center justify-between">
          <span class="font-bold">数据备份与恢复</span>
          <el-button
            type="primary"
            :loading="creating"
            @click="handleCreate"
          >
            立即备份
          </el-button>
        </div>
      </template>

      <el-alert
        class="mb-4"
        type="warning"
        :closable="false"
        show-icon
        title="备份功能仅支持 SQLite 数据库。恢复操作会覆盖当前数据库文件。建议定期创建备份以防数据丢失。"
      />

      <el-table
        v-loading="loading"
        :data="dataList"
        border
        table-layout="auto"
        show-overflow-tooltip
        :header-cell-style="{
          background: 'var(--el-fill-color-light)',
          color: 'var(--el-text-color-primary)'
        }"
        empty-text="暂无备份文件，点击「立即备份」创建第一个备份"
      >
        <el-table-column type="index" label="#" width="60" align="center" />
        <el-table-column
          prop="filename"
          label="备份文件名"
          min-width="260"
        />
        <el-table-column label="文件大小" width="120" align="center">
          <template #default="{ row }">
            {{ formatSize(row.size) }}
          </template>
        </el-table-column>
        <el-table-column
          prop="createdAt"
          label="创建时间"
          width="180"
          align="center"
        />
        <el-table-column
          label="操作"
          width="260"
          align="center"
          fixed="right"
        >
          <template #default="{ row }">
            <el-button
              size="small"
              type="primary"
              link
              @click="handleDownload(row)"
            >
              下载
            </el-button>
            <el-button
              v-if="isSuperAdmin"
              size="small"
              type="warning"
              link
              @click="handleRestore(row)"
            >
              恢复
            </el-button>
            <el-button
              v-if="isSuperAdmin"
              size="small"
              type="danger"
              link
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<style lang="scss" scoped>
.main-content {
  margin: 24px !important;
}
</style>
