import { reactive, ref, onMounted, h } from "vue";
import { ElMessage, ElMessageBox, ElTag } from "element-plus";
import { addDialog } from "@/components/ReDialog";
import type { PaginationProps } from "@pureadmin/table";
import editForm from "./form.vue";
import durationForm from "./durationForm.vue";
import memberDetail from "./memberDetail.vue";
import bindingsView from "./bindingsView.vue";
import blacklistForm from "./blacklistForm.vue";
import batchRechargeForm from "./batchRechargeForm.vue";
import {
  getAgentMembers,
  createAgentMember,
  setAgentMemberStatus,
  rechargeAgentMember,
  deductAgentMember,
  resetAgentMemberPassword,
  updateAgentMemberRemark,
  clearAgentMemberBindings,
  getAgentMemberBindings,
  blacklistAgentMember,
  batchRechargeAgentMembers,
  batchDeleteAgentMembers,
  getAgentApps
} from "@/api/agent";

// 来源类型：0注册 1卡密
const TYPE_META: Record<number, { text: string; type: any }> = {
  0: { text: "注册账号", type: "primary" },
  1: { text: "卡密账号", type: "warning" }
};
// 状态：0封停 1正常 2黑名单
const STATUS_META: Record<number, { text: string; type: any }> = {
  0: { text: "已封停", type: "info" },
  1: { text: "正常", type: "success" },
  2: { text: "黑名单", type: "danger" }
};

export function useAgentMember() {
  const form = reactive({
    search: "",
    app_uuid: "",
    type: "",
    status: ""
  });

  const dataList = ref<any[]>([]);
  const loading = ref(true);
  const apps = ref<any[]>([]);

  const pagination = reactive<PaginationProps>({
    total: 0,
    pageSize: 30,
    currentPage: 1,
    background: true
  });

  const columns: TableColumnList = [
    { type: "selection", width: 55, align: "center" },
    { label: "用户名", prop: "username", minWidth: 140 },
    {
      label: "所属应用",
      prop: "app_uuid",
      minWidth: 130,
      cellRenderer: ({ row }) => {
        const app = apps.value.find(a => a.uuid === row.app_uuid);
        return app ? app.name : "未知应用";
      }
    },
    {
      label: "类型",
      prop: "type",
      minWidth: 100,
      cellRenderer: ({ row }) => {
        const meta = TYPE_META[row.type] ?? { text: "未知", type: "info" };
        return h(ElTag, { type: meta.type, effect: "light" }, () => meta.text);
      }
    },
    {
      label: "状态",
      prop: "status",
      minWidth: 90,
      cellRenderer: ({ row }) => {
        const meta = STATUS_META[row.status] ?? { text: "未知", type: "info" };
        return h(ElTag, { type: meta.type, effect: "light" }, () => meta.text);
      }
    },
    {
      label: "到期时间",
      prop: "expired_at",
      minWidth: 160,
      cellRenderer: ({ row }) => row.expired_at
    },
    {
      label: "最近登录",
      prop: "last_login_at",
      minWidth: 160,
      cellRenderer: ({ row }) => row.last_login_at || "—"
    },
    { label: "备注", prop: "remark", minWidth: 120 },
    { label: "创建时间", prop: "created_at", minWidth: 160 },
    { label: "操作", fixed: "right", width: 260, slot: "operation" }
  ];

  async function fetchApps() {
    try {
      const { code, data } = await getAgentApps();
      if (code === 0 && Array.isArray(data)) {
        apps.value = data;
      }
    } catch (e) {
      console.error(e);
    }
  }

  async function onSearch() {
    loading.value = true;
    try {
      const { code, data, count } = await getAgentMembers({
        page: pagination.currentPage,
        limit: pagination.pageSize,
        search: form.search,
        app_uuid: form.app_uuid,
        type: form.type,
        status: form.status
      });
      if (code === 0) {
        dataList.value = data || [];
        pagination.total = count || 0;
      }
    } catch (e) {
      console.error(e);
    } finally {
      loading.value = false;
    }
  }

  const resetFormSearch = formEl => {
    if (!formEl) return;
    formEl.resetFields();
    onSearch();
  };

  // ===== 新增用户弹窗 =====
  function openCreateDialog() {
    const dialogFormRef = ref();
    addDialog({
      title: "新增终端账号",
      props: {
        formInline: {
          app_uuid: form.app_uuid || "",
          username: "",
          password: "",
          duration_value: 30,
          duration_unit: "day",
          remark: ""
        },
        apps: apps.value
      },
      width: "600px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(editForm, { ref: dialogFormRef } as any),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => (options.visible = false)
        },
        {
          label: "保存",
          type: "primary",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => {
            const inst = dialogFormRef.value;
            if (!inst) return;
            inst.getRef().validate(async valid => {
              if (!valid) return;
              const { code, msg } = await createAgentMember(
                options.props.formInline
              );
              if (code === 0) {
                ElMessage.success("创建成功");
                options.visible = false;
                onSearch();
              } else {
                ElMessage.error(msg || "创建失败");
              }
            });
          }
        }
      ]
    });
  }

  // ===== 充值/扣减时长弹窗 =====
  function openDurationDialog(row: any, mode: "recharge" | "deduct") {
    const dialogFormRef = ref();
    const isRecharge = mode === "recharge";
    addDialog({
      title: `${isRecharge ? "充值" : "扣时"} - ${row.username}`,
      props: {
        formInline: { duration_value: 30, duration_unit: "day" },
        allowPermanent: isRecharge
      },
      width: "420px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(durationForm, { ref: dialogFormRef } as any),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => (options.visible = false)
        },
        {
          label: "确定",
          type: "primary",
          text: true,
          bg: true,
          btnClick: async ({ dialog: { options } }) => {
            const payload = { id: row.id, ...options.props.formInline };
            const { code, msg } = isRecharge
              ? await rechargeAgentMember(payload)
              : await deductAgentMember(payload);
            if (code === 0) {
              ElMessage.success(isRecharge ? "充值成功" : "扣时成功");
              options.visible = false;
              onSearch();
            } else {
              ElMessage.error(msg || "操作失败");
            }
          }
        }
      ]
    });
  }

  // ===== 详情弹窗 =====
  function openDetailDialog(row: any) {
    addDialog({
      title: `用户详情 - ${row.username}`,
      width: "640px",
      draggable: true,
      closeOnClickModal: false,
      hideFooter: true,
      contentRenderer: () => h(memberDetail, { row })
    });
  }

  // ===== 绑定信息弹窗 =====
  async function openBindingsDialog(row: any) {
    const { code, data } = await getAgentMemberBindings({
      member_uuid: row.uuid
    });
    const bindings = code === 0 ? data || [] : [];
    addDialog({
      title: `绑定信息 - ${row.username}`,
      width: "720px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(bindingsView, { bindings }),
      footerButtons: [
        {
          label: "关闭",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => (options.visible = false)
        },
        {
          label: "清空绑定",
          type: "danger",
          text: true,
          bg: true,
          btnClick: async ({ dialog: { options } }) => {
            try {
              await ElMessageBox.confirm(
                `确认清空 ${row.username} 的全部机器码/IP 绑定吗？`,
                "提示",
                { type: "warning" }
              );
              const { code, msg } = await clearAgentMemberBindings({
                uuid: row.uuid
              });
              if (code === 0) {
                ElMessage.success("已清空绑定");
                options.visible = false;
              } else {
                ElMessage.error(msg || "解绑失败");
              }
            } catch {
              // cancelled
            }
          }
        }
      ]
    });
  }

  // ===== 拉黑账号弹窗 =====
  function openBlacklistDialog(row: any) {
    addDialog({
      title: `拉黑账号 - ${row.username}`,
      width: "520px",
      draggable: true,
      closeOnClickModal: false,
      props: {
        formInline: {
          username: row.username,
          blacklist_device: false,
          blacklist_ip: false
        }
      },
      contentRenderer: () => h(blacklistForm),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => (options.visible = false)
        },
        {
          label: "确认拉黑",
          type: "danger",
          text: true,
          bg: true,
          btnClick: async ({ dialog: { options } }) => {
            const f = (options.props as any).formInline;
            const { code, msg, data } = await blacklistAgentMember({
              id: row.id,
              blacklist_device: f.blacklist_device,
              blacklist_ip: f.blacklist_ip
            });
            if (code === 0) {
              const extra =
                data && (data.device || data.ip || data.region)
                  ? `（设备+${data.device} / IP+${data.ip} / 地区+${data.region}）`
                  : "";
              ElMessage.success(`已拉黑${extra}`);
              options.visible = false;
              onSearch();
            } else {
              ElMessage.error(msg || "拉黑失败");
            }
          }
        }
      ]
    });
  }

  // ===== 批量加时弹窗 =====
  function openBatchRechargeDialog(
    selectedIds: number[],
    selectedNum: number
  ) {
    addDialog({
      title: "批量加时",
      width: "600px",
      draggable: true,
      closeOnClickModal: false,
      props: {
        formInline: {
          scope: selectedNum > 0 ? "selected" : "all",
          app_uuid: "",
          duration_value: 1,
          duration_unit: "day",
          selectedNum,
          remark: ""
        }
      },
      contentRenderer: () =>
        h(batchRechargeForm, { apps: apps.value } as any),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => (options.visible = false)
        },
        {
          label: "确认",
          type: "primary",
          text: true,
          bg: true,
          btnClick: async ({ dialog: { options } }) => {
            const f = (options.props as any).formInline;
            if (!f.duration_value || f.duration_value <= 0) {
              ElMessage.warning("请填写要增加的时长");
              return;
            }
            const payload: any = {
              duration_value: f.duration_value,
              duration_unit: f.duration_unit,
              remark: f.remark || ""
            };
            if (f.scope === "all") {
              payload.all = true;
              payload.app_uuid = f.app_uuid;
              try {
                await ElMessageBox.confirm(
                  f.app_uuid
                    ? "确认为该应用下的全体账号批量加时吗？"
                    : "确认为『所有应用的全体账号』批量加时吗？此操作影响范围很大。",
                  "提示",
                  { type: "warning" }
                );
              } catch {
                return;
              }
            } else {
              if (!selectedIds.length) {
                ElMessage.warning("请先勾选账号，或改为『全体账号』");
                return;
              }
              payload.ids = selectedIds;
            }
            const { code, msg, data } = await batchRechargeAgentMembers(
              payload
            );
            if (code === 0) {
              ElMessage({
                type: "success",
                duration: 4000,
                message: `操作完成（命中${data?.total ?? 0}：加时${data?.time_added ?? 0}/永久跳过${data?.skip_permanent ?? 0}）`
              });
              options.visible = false;
              onSearch();
            } else {
              ElMessage.error(msg || "操作失败");
            }
          }
        }
      ]
    });
  }

  // ===== 重置密码 =====
  async function handleResetPassword(row: any) {
    try {
      const { value } = await ElMessageBox.prompt(
        `为用户 ${row.username} 设置新密码`,
        "重置密码",
        {
          confirmButtonText: "确定",
          cancelButtonText: "取消",
          inputType: "password",
          inputValidator: (v: string) =>
            v && v.length >= 6 ? true : "密码至少 6 位"
        }
      );
      const { code, msg } = await resetAgentMemberPassword({
        id: row.id,
        password: value
      });
      if (code === 0) {
        ElMessage.success("密码已重置");
      } else {
        ElMessage.error(msg || "重置失败");
      }
    } catch {
      // cancelled
    }
  }

  // ===== 修改备注 =====
  async function handleUpdateRemark(row: any) {
    try {
      const { value } = await ElMessageBox.prompt(
        `修改用户 ${row.username} 的备注`,
        "修改备注",
        {
          confirmButtonText: "保存",
          cancelButtonText: "取消",
          inputValue: row.remark || "",
          inputType: "textarea"
        }
      );
      const { code, msg } = await updateAgentMemberRemark({
        id: row.id,
        remark: value ?? ""
      });
      if (code === 0) {
        ElMessage.success("备注已更新");
        onSearch();
      } else {
        ElMessage.error(msg || "更新失败");
      }
    } catch {
      // cancelled
    }
  }

  // ===== 设置状态 =====
  async function handleSetStatus(row: any, status: number) {
    const { code, msg } = await setAgentMemberStatus({
      ids: [row.id],
      status
    });
    if (code === 0) {
      ElMessage.success("操作成功");
      onSearch();
    } else {
      ElMessage.error(msg || "操作失败");
    }
  }

  // ===== 删除单个 =====
  async function handleDelete(row: any) {
    try {
      await ElMessageBox.confirm(
        `确认删除用户 <strong style="color:red">${row.username}</strong> 吗？<br><span style="color:red;font-size:12px;">将同时清除其绑定记录，且不可恢复！</span>`,
        "提示",
        { type: "warning", dangerouslyUseHTMLString: true }
      );
      const { code, msg } = await batchDeleteAgentMembers({ ids: [row.id] });
      if (code === 0) {
        ElMessage.success("删除成功");
        onSearch();
      } else {
        ElMessage.error(msg || "删除失败");
      }
    } catch {
      // cancelled
    }
  }

  function handleSizeChange(val: number) {
    pagination.pageSize = val;
    onSearch();
  }

  function handleCurrentChange(val: number) {
    pagination.currentPage = val;
    onSearch();
  }

  onMounted(() => {
    fetchApps();
    onSearch();
  });

  return {
    form,
    loading,
    columns,
    dataList,
    pagination,
    apps,
    onSearch,
    resetFormSearch,
    openCreateDialog,
    openDurationDialog,
    handleResetPassword,
    handleUpdateRemark,
    handleSetStatus,
    openBindingsDialog,
    openDetailDialog,
    openBlacklistDialog,
    openBatchRechargeDialog,
    handleDelete,
    handleSizeChange,
    handleCurrentChange
  };
}
