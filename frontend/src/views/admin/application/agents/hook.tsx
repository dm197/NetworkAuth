import { reactive, ref, onMounted, h } from "vue";
import { message } from "@/utils/message";
import { addDialog } from "@/components/ReDialog";
import { ElMessageBox, ElTag } from "element-plus";
import type { PaginationProps } from "@pureadmin/table";
import dayjs from "dayjs";
import createForm from "./form.vue";
import editForm from "./editForm.vue";
import rechargeForm from "./rechargeForm.vue";
import cardConfigForm from "./cardConfigForm.vue";
import permissionForm from "./permissionForm.vue";
import {
  getAgentList,
  createAgent,
  setAgentStatus,
  deleteAgent,
  rechargeAgent,
  getAgentBalances,
  resetAgentPassword,
  updateAgentRemark,
  updateAgentApps,
  getAgentCardConfigs,
  saveAgentCardConfig,
  getAgentPermissions,
  saveAgentPermissions
} from "@/api/admin/agent";
import { getAppsSimple } from "@/api/admin/app";
import { getCardPackages } from "@/api/admin/cardPackage";

interface ConfigItem {
  app_uuid: string;
  app_name: string;
  card_package_id: number;
  card_package_uuid: string;
  package_name: string;
  package_duration: number;
  market_price: number;
  agent_price: number;
  agent_price_type: number; // 0=按元 1=按折
  enabled: boolean;
}

export function useAgent() {
  const form = reactive({
    search: "",
    app_uuid: ""
  });

  const dataList = ref([]);
  const loading = ref(true);
  const apps = ref([]);

  const pagination = reactive<PaginationProps>({
    total: 0,
    pageSize: 30,
    currentPage: 1,
    background: true
  });

  const columns: TableColumnList = [
    { label: "", width: 55, align: "center", slot: "selection" },
    { label: "代理账号", prop: "username", minWidth: 130 },
    {
      label: "层级",
      prop: "level",
      width: 80,
      cellRenderer: ({ row }) => `L${row.level ?? 1}`
    },
    { label: "所属应用", prop: "app_names", minWidth: 140 },
    {
      label: "当前余额",
      prop: "balance",
      minWidth: 110,
      cellRenderer: ({ row }) =>
        h(
          "span",
          { style: "color: var(--el-color-success); font-weight: 600" },
          `¥ ${Number(row.balance ?? 0).toFixed(2)}`
        )
    },
    { label: "下级代理", prop: "sub_agent_count", width: 90 },
    { label: "开卡数", prop: "card_count", width: 80 },
    {
      label: "状态",
      prop: "status",
      width: 90,
      cellRenderer: ({ row }) =>
        h(
          ElTag,
          { type: row.status === 1 ? "success" : "danger", effect: "light" },
          () => (row.status === 1 ? "启用" : "禁用")
        )
    },
    {
      label: "上级代理",
      prop: "parent_username",
      minWidth: 110,
      cellRenderer: ({ row }) => row.parent_username || "管理员"
    },
    { label: "备注", prop: "remark", minWidth: 120 },
    {
      label: "创建时间",
      prop: "created_at",
      minWidth: 160,
      formatter: (row: any) =>
        row.created_at
          ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
          : "-"
    },
    { label: "操作", fixed: "right", width: 100, slot: "operation" }
  ];

  async function fetchApps() {
    try {
      const { code, data } = await getAppsSimple();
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
      const { code, data, count } = await getAgentList({
        page: pagination.currentPage,
        limit: pagination.pageSize,
        app_uuid: form.app_uuid,
        search: form.search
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

  // 开通代理
  function openCreateDialog() {
    const dialogFormRef = ref();
    addDialog({
      title: "开通代理",
      props: {
        formInline: {
          username: "",
          password: "",
          app_uuids: [],
          remark: ""
        },
        apps: apps.value
      },
      width: "560px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(createForm, { ref: dialogFormRef } as any),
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
              const cur = options.props.formInline;
              try {
                const { code, msg } = await createAgent({
                  username: cur.username,
                  password: cur.password,
                  app_uuids: Array.isArray(cur.app_uuids)
                    ? cur.app_uuids.join(",")
                    : cur.app_uuids,
                  remark: cur.remark
                });
                if (code === 0) {
                  message("开通成功", { type: "success" });
                  options.visible = false;
                  onSearch();
                } else {
                  message(msg || "开通失败", { type: "error" });
                }
              } catch (e: any) {
                console.error(e);
                const errMsg = e?.response?.data?.msg;
                message(errMsg || "网络错误，开通代理失败", { type: "error" });
              }
            });
          }
        }
      ]
    });
  }

  // 代理充值/扣款
  async function openRechargeDialog(row: any) {
    const dialogFormRef = ref();
    // 解析代理的授权应用，构建下拉选项
    const appMap = new Map<string, string>();
    apps.value.forEach((a: any) => appMap.set(a.uuid, a.name));
    const agentApps = String(row.app_uuids || "")
      .split(",")
      .map((s: string) => s.trim())
      .filter(Boolean)
      .map((uuid: string) => ({
        uuid,
        name: appMap.get(uuid) || `应用(${uuid.slice(0, 8)})`
      }));

    // 获取代理各应用余额
    let appBalances: any[] = [];
    try {
      const balRes = await getAgentBalances({ agent_id: row.id });
      if (balRes.code === 0 && Array.isArray(balRes.data)) {
        appBalances = balRes.data;
      }
    } catch (e) {
      console.error("获取应用余额失败", e);
    }

    addDialog({
      title: `代理充值 - ${row.username}`,
      props: {
        formInline: {
          type: 0,
          amount: undefined,
          app_uuids: [],
          remark: ""
        },
        agent: {
          username: row.username,
          balance: row.balance
        },
        apps: agentApps,
        appBalances
      },
      width: "560px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(rechargeForm, { ref: dialogFormRef } as any),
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
          btnClick: ({ dialog: { options } }) => {
            const inst = dialogFormRef.value;
            if (!inst) return;
            inst.getRef().validate(async valid => {
              if (!valid) return;
              const cur = options.props.formInline;
              try {
                const { code, msg } = await rechargeAgent({
                  id: row.id,
                  type: cur.type,
                  amount: cur.amount,
                  app_uuids: Array.isArray(cur.app_uuids)
                    ? cur.app_uuids.join(",")
                    : cur.app_uuids,
                  remark: cur.remark
                });
                if (code === 0) {
                  message(cur.type === 0 ? "充值成功" : "扣款成功", {
                    type: "success"
                  });
                  options.visible = false;
                  onSearch();
                } else {
                  message(msg || "操作失败", { type: "error" });
                }
              } catch (e: any) {
                console.error(e);
                const errMsg = e?.response?.data?.msg;
                message(errMsg || "网络错误，操作失败", { type: "error" });
              }
            });
          }
        }
      ]
    });
  }

  // 卡密配置
  async function openCardConfigDialog(row: any) {
    const dialogFormRef = ref();
    try {
      // 并行获取全部套餐与当前代理已有配置
      const [pkgRes, cfgRes] = await Promise.all([
        getCardPackages(),
        getAgentCardConfigs({ agent_id: row.id })
      ]);
      const allPackages = pkgRes.code === 0 ? pkgRes.data || [] : [];
      const existingConfigs = cfgRes.code === 0 ? cfgRes.data || [] : [];

      // 应用名映射
      const appMap = new Map<string, string>();
      apps.value.forEach((a: any) => appMap.set(a.uuid, a.name));

      // 解析当前代理的授权应用（app_uuids 逗号分隔）
      const agentAppUUIDs = String(row.app_uuids || "")
        .split(",")
        .map((s: string) => s.trim())
        .filter(Boolean);

      // 笛卡尔积：每个应用 × 每个套餐，独立配置
      const merged: ConfigItem[] = [];
      for (const appUUID of agentAppUUIDs) {
        const appName = appMap.get(appUUID) || `应用(${appUUID.slice(0, 8)})`;
        for (const pkg of allPackages) {
          const matched = existingConfigs.find(
            (c: any) =>
              c.app_uuid === appUUID && c.card_package_uuid === pkg.uuid
          );
          merged.push({
            app_uuid: appUUID,
            app_name: appName,
            card_package_id: pkg.id,
            card_package_uuid: pkg.uuid,
            package_name: pkg.name,
            package_duration: pkg.duration,
            market_price: matched ? Number(matched.market_price ?? 0) : undefined,
            agent_price: matched ? Number(matched.agent_price ?? 0) : undefined,
            agent_price_type: matched
              ? Number(matched.agent_price_type ?? 0)
              : 0,
            enabled: matched ? !!matched.enabled : false
          });
        }
      }

      addDialog({
        title: `卡密配置 - ${row.username}`,
        props: {
          configs: merged
        },
        width: "820px",
        draggable: true,
        closeOnClickModal: false,
        contentRenderer: () => h(cardConfigForm, { ref: dialogFormRef } as any),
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
            btnClick: async ({ dialog: { options } }) => {
              const inst = dialogFormRef.value;
              if (!inst) return;
              const configs = inst.getConfigs();
              const { code, msg } = await saveAgentCardConfig({
                agent_id: row.id,
                configs: configs.map((c: ConfigItem) => ({
                  app_uuid: c.app_uuid,
                  card_package_id: c.card_package_id,
                  card_package_uuid: c.card_package_uuid,
                  market_price: c.market_price,
                  agent_price: c.agent_price,
                  agent_price_type: c.agent_price_type,
                  enabled: c.enabled
                }))
              });
              if (code === 0) {
                message("保存成功", { type: "success" });
                options.visible = false;
              } else {
                message(msg || "保存失败", { type: "error" });
              }
            }
          }
        ]
      });
    } catch (e) {
      console.error(e);
      message("加载卡密配置失败", { type: "error" });
    }
  }

  // 权限管理
  async function openPermissionDialog(row: any) {
    const dialogFormRef = ref();
    try {
      const { code, data } = await getAgentPermissions({ agent_id: row.id });
      const perms = code === 0 && Array.isArray(data) ? data : [];
      addDialog({
        title: `权限设置 - ${row.username}`,
        props: {
          permissions: perms
        },
        width: "720px",
        draggable: true,
        closeOnClickModal: false,
        contentRenderer: () =>
          h(permissionForm, { ref: dialogFormRef } as any),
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
            btnClick: async ({ dialog: { options } }) => {
              const inst = dialogFormRef.value;
              if (!inst) return;
              const perms = inst.getPermissions();
              const permsMap: Record<string, boolean> = {};
              perms.forEach((p: any) => {
                permsMap[p.key] = p.enabled;
              });
              const { code, msg } = await saveAgentPermissions({
                agent_id: row.id,
                perms: permsMap
              });
              if (code === 0) {
                message("保存成功", { type: "success" });
                options.visible = false;
              } else {
                message(msg || "保存失败", { type: "error" });
              }
            }
          }
        ]
      });
    } catch (e) {
      console.error(e);
      message("加载权限失败", { type: "error" });
    }
  }

  async function handleResetPassword(row: any) {
    try {
      const { value } = await ElMessageBox.prompt(
        `为代理 ${row.username} 设置新密码`,
        "重置密码",
        {
          confirmButtonText: "确定",
          cancelButtonText: "取消",
          inputType: "password",
          inputValidator: (v: string) =>
            v && v.length >= 6 ? true : "密码至少 6 位"
        }
      );
      const { code, msg } = await resetAgentPassword({
        id: row.id,
        password: value
      });
      if (code === 0) {
        message("密码已重置", { type: "success" });
      } else {
        message(msg || "重置失败", { type: "error" });
      }
    } catch {
      // cancelled
    }
  }

  async function handleUpdateRemark(row: any) {
    try {
      const { value } = await ElMessageBox.prompt(
        `修改代理 ${row.username} 的备注`,
        "修改备注",
        {
          confirmButtonText: "保存",
          cancelButtonText: "取消",
          inputValue: row.remark || "",
          inputType: "textarea"
        }
      );
      const { code, msg } = await updateAgentRemark({
        id: row.id,
        remark: value ?? ""
      });
      if (code === 0) {
        message("备注已更新", { type: "success" });
        onSearch();
      } else {
        message(msg || "更新失败", { type: "error" });
      }
    } catch {
      // cancelled
    }
  }

  // 编辑代理所属应用
  function openEditDialog(row: any) {
    const dialogFormRef = ref();
    addDialog({
      title: `编辑代理 - ${row.username}`,
      props: {
        formInline: {
          username: row.username,
          app_uuids: String(row.app_uuids || "")
            .split(",")
            .map((s: string) => s.trim())
            .filter(Boolean),
          remark: row.remark || ""
        },
        apps: apps.value
      },
      width: "560px",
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
              const cur = options.props.formInline;
              try {
                const { code, msg } = await updateAgentApps({
                  id: row.id,
                  app_uuids: Array.isArray(cur.app_uuids)
                    ? cur.app_uuids.join(",")
                    : cur.app_uuids
                });
                if (code !== 0) {
                  message(msg || "更新失败", { type: "error" });
                  return;
                }
                await updateAgentRemark({ id: row.id, remark: cur.remark || "" });
                message("更新成功", { type: "success" });
                options.visible = false;
                onSearch();
              } catch (e: any) {
                console.error(e);
                const errMsg = e?.response?.data?.msg;
                message(errMsg || "网络错误，更新失败", { type: "error" });
              }
            });
          }
        }
      ]
    });
  }

  async function handleSetStatus(row: any, status: number) {
    const { code, msg } = await setAgentStatus({ id: row.id, status });
    if (code === 0) {
      message("操作成功", { type: "success" });
      onSearch();
    } else {
      message(msg || "操作失败", { type: "error" });
    }
  }

  async function handleDelete(row: any) {
    try {
      await ElMessageBox.confirm(
        `确认删除代理 <strong style="color:red">${row.username}</strong> 吗？<br><span style="color:red;font-size:12px;">此操作不可恢复！</span>`,
        "提示",
        { type: "warning", dangerouslyUseHTMLString: true }
      );
      const { code, msg } = await deleteAgent({ id: row.id });
      if (code === 0) {
        message("删除成功", { type: "success" });
        onSearch();
      } else {
        message(msg || "删除失败", { type: "error" });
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
    openRechargeDialog,
    openCardConfigDialog,
    openPermissionDialog,
    openEditDialog,
    handleResetPassword,
    handleUpdateRemark,
    handleSetStatus,
    handleDelete,
    handleSizeChange,
    handleCurrentChange
  };
}
