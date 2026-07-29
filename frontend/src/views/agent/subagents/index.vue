<script setup lang="ts">
import { ref, reactive, onMounted, h } from "vue";
import { ElMessageBox, ElTag } from "element-plus";
import { message } from "@/utils/message";
import { addDialog } from "@/components/ReDialog";
import { PureTableBar } from "@/components/RePureTableBar";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";
import type { PaginationProps } from "@pureadmin/table";
import dayjs from "dayjs";
import {
  getSubAgentList,
  createSubAgent,
  rechargeSubAgent,
  getSubAgentBalances,
  getSubAgentCardConfigs,
  saveSubAgentCardConfig,
  getSubAgentPermissions,
  saveSubAgentPermissions,
  editSubAgent,
  resetSubAgentPassword,
  updateSubAgentRemark,
  setSubAgentStatus,
  deleteSubAgent,
  getAgentApps
} from "@/api/agent";
import createForm from "./createForm.vue";
import rechargeForm from "./rechargeForm.vue";
import editForm from "./editForm.vue";
import cardConfigForm from "./cardConfigForm.vue";
import permissionForm from "./permissionForm.vue";

defineOptions({
  name: "AgentSubAgents"
});

const formRef = ref();

const form = reactive({
  search: "",
  app_uuid: ""
});

const dataList = ref([]);
const loading = ref(true);
const apps = ref([]);

// 当前选中的代理行
const selectedRow = ref<any>(null);
const selectedRowId = ref<number | null>(null);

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
    const { code, data, count } = await getSubAgentList({
      page: pagination.currentPage,
      limit: pagination.pageSize,
      search: form.search,
      app_uuid: form.app_uuid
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

// ===== 开通下级代理 弹窗（使用 addDialog + SFC 组件）=====
const openCreate = () => {
  const dialogFormRef = ref();
  addDialog({
    title: "开通下级代理",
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
              const { code, msg } = await createSubAgent({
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
              if (!e.handled) {
                const errMsg = e?.response?.data?.msg;
                message(errMsg || e.message || "网络错误，开通代理失败", {
                  type: "error"
                });
              }
            }
          });
        }
      }
    ]
  });
};

// ===== 下级充值 弹窗（使用 addDialog + SFC 组件）=====
const openRechargeDialog = async (row: any) => {
  if (!row) {
    message("请先选择一个下级代理", { type: "warning" });
    return;
  }
  // 解析选中代理的授权应用，构建充值弹窗下拉选项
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

  // 获取下级代理各应用余额
  let appBalances: any[] = [];
  try {
    const balRes = await getSubAgentBalances({ agent_id: row.id });
    if (balRes.code === 0 && Array.isArray(balRes.data)) {
      appBalances = balRes.data;
    }
  } catch (e) {
    console.error("获取应用余额失败", e);
  }

  const dialogFormRef = ref();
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
              const { code, msg } = await rechargeSubAgent({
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
              if (!e.handled) {
                const errMsg = e?.response?.data?.msg;
                message(errMsg || e.message || "网络错误，操作失败", { type: "error" });
              }
            }
          });
        }
      }
    ]
  });
};

// ===== 卡密配置 弹窗（使用 addDialog + SFC 组件）=====
const openCardConfig = async (row: any) => {
  if (!row) {
    message("请先选择一个下级代理", { type: "warning" });
    return;
  }
  const dialogFormRef = ref();
  let configs: any[] = [];
  try {
    const { code, data } = await getSubAgentCardConfigs({
      agent_id: row.id
    });
    if (code === 0) {
      configs = (data || []).map((item: any) => ({
        card_package_id: item.card_package_id,
        card_package_uuid: item.card_package_uuid || "",
        app_uuid: item.app_uuid || "",
        package_name: item.package_name || `套餐${item.card_package_id}`,
        package_duration: item.package_duration ?? 0,
        app_name: item.app_name || "",
        enabled: item.enabled === 1 || item.enabled === true,
        market_price: item.market_price ?? 0,
        agent_price: item.agent_price ?? 0,
        agent_price_type: Number(item.agent_price_type ?? 0)
      }));
    }
  } catch (e: any) {
    if (!e.handled) message(e.message || "获取卡密配置失败", { type: "error" });
    return;
  }

  addDialog({
    title: `卡密配置 - ${row.username}`,
    props: { configs },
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
          const cfgs = inst.getConfigs();
          try {
            const { code, msg } = await saveSubAgentCardConfig({
              agent_id: row.id,
              configs: cfgs.map((c: any) => ({
                card_package_id: c.card_package_id,
                card_package_uuid: c.card_package_uuid,
                app_uuid: c.app_uuid,
                enabled: !!c.enabled,
                market_price: Number(c.market_price) || 0,
                agent_price: Number(c.agent_price) || 0,
                agent_price_type: Number(c.agent_price_type) || 0
              }))
            });
            if (code === 0) {
              message("保存成功", { type: "success" });
              options.visible = false;
            } else {
              message(msg || "保存失败", { type: "error" });
            }
          } catch (e: any) {
            if (!e.handled) message(e.message || "保存失败", { type: "error" });
          }
        }
      }
    ]
  });
};

// ===== 权限配置 弹窗（使用 addDialog + SFC 组件）=====
const openPermissions = async (row: any) => {
  if (!row) {
    message("请先选择一个下级代理", { type: "warning" });
    return;
  }
  const dialogFormRef = ref();
  let perms: any[] = [];
  try {
    const { code, data } = await getSubAgentPermissions({
      agent_id: row.id
    });
    if (code === 0) {
      perms = (data || []).map((item: any) => ({
        key: item.key || item.code || "",
        name: item.name || item.label || item.key || "",
        enabled: item.enabled === 1 || item.enabled === true
      }));
    }
  } catch (e: any) {
    if (!e.handled) message(e.message || "获取权限列表失败", { type: "error" });
    return;
  }

  addDialog({
    title: `权限设置 - ${row.username}`,
    props: { permissions: perms },
    width: "720px",
    draggable: true,
    closeOnClickModal: false,
    contentRenderer: () => h(permissionForm, { ref: dialogFormRef } as any),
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
          const permsArr = inst.getPermissions();
          const permsMap: Record<string, boolean> = {};
          permsArr.forEach((p: any) => {
            permsMap[p.key] = !!p.enabled;
          });
          try {
            const { code, msg } = await saveSubAgentPermissions({
              agent_id: row.id,
              perms: permsMap
            });
            if (code === 0) {
              message("保存成功", { type: "success" });
              options.visible = false;
            } else {
              message(msg || "保存失败", { type: "error" });
            }
          } catch (e: any) {
            if (!e.handled) message(e.message || "保存失败", { type: "error" });
          }
        }
      }
    ]
  });
};

// ===== 编辑下级代理 弹窗（使用 addDialog + SFC 组件）=====
const openEdit = (row: any) => {
  const dialogFormRef = ref();
  const raw = row.app_uuids || "";
  const appUuids = raw
    ? String(raw)
        .split(",")
        .map((s: string) => s.trim())
        .filter(Boolean)
    : [];

  addDialog({
    title: "编辑下级代理",
    props: {
      formInline: {
        username: row.username,
        app_uuids: appUuids,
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
              const { code, msg } = await editSubAgent({
                id: row.id,
                app_uuids: Array.isArray(cur.app_uuids)
                  ? cur.app_uuids.join(",")
                  : cur.app_uuids
              });
              if (code !== 0) {
                message(msg || "更新失败", { type: "error" });
                return;
              }
              await updateSubAgentRemark({ id: row.id, remark: cur.remark || "" });
              message("更新成功", { type: "success" });
              options.visible = false;
              onSearch();
            } catch (e: any) {
              if (!e.handled) {
                const errMsg = e?.response?.data?.msg;
                message(errMsg || e.message || "网络错误，更新失败", { type: "error" });
              }
            }
          });
        }
      }
    ]
  });
};

// ===== 行操作 =====
function onRadioChange(row: any) {
  selectedRow.value = row;
}

function onSelectionChange(val: boolean, row: any) {
  if (val) {
    selectedRowId.value = row.id;
    selectedRow.value = row;
  } else {
    selectedRowId.value = null;
    selectedRow.value = null;
  }
}

function onRowCommand(command: string, row: any) {
  switch (command) {
    case "edit":
      openEdit(row);
      break;
    case "resetPwd":
      handleResetPassword(row);
      break;
    case "enable":
      handleSetStatus(row, 1);
      break;
    case "disable":
      handleSetStatus(row, 0);
      break;
    case "delete":
      handleDelete(row);
      break;
  }
}

async function handleResetPassword(row: any) {
  try {
    const { value } = await ElMessageBox.prompt(
      `为下级代理 ${row.username} 设置新密码`,
      "重置密码",
      {
        confirmButtonText: "确定",
        cancelButtonText: "取消",
        inputType: "password",
        inputValidator: (v: string) =>
          v && v.length >= 6 ? true : "密码至少 6 位"
      }
    );
    const { code, msg } = await resetSubAgentPassword({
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
      `修改下级代理 ${row.username} 的备注`,
      "修改备注",
      {
        confirmButtonText: "保存",
        cancelButtonText: "取消",
        inputValue: row.remark || "",
        inputType: "textarea"
      }
    );
    const { code, msg } = await updateSubAgentRemark({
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

async function handleSetStatus(row: any, status: number) {
  const { code, msg } = await setSubAgentStatus({
    id: row.id,
    status
  });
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
      `确认删除下级代理 <strong style="color:red">${row.username}</strong> 吗？<br><span style="color:red;font-size:12px;">此操作不可恢复！</span>`,
      "提示",
      { type: "warning", dangerouslyUseHTMLString: true }
    );
    const { code, msg } = await deleteSubAgent({ id: row.id });
    if (code === 0) {
      message("删除成功", { type: "success" });
      selectedRow.value = null;
      selectedRowId.value = null;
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
</script>

<template>
  <div class="main">
    <el-form
      ref="formRef"
      :inline="true"
      :model="form"
      class="search-form bg-bg_color w-full pl-8 pt-3 overflow-auto"
    >
      <el-form-item label="关键词" prop="search">
        <el-input
          v-model="form.search"
          placeholder="代理账号/备注"
          clearable
          class="w-[180px]!"
          @keyup.enter="onSearch"
        />
      </el-form-item>

      <el-form-item label="所属应用" prop="app_uuid">
        <el-select
          v-model="form.app_uuid"
          placeholder="请选择应用"
          clearable
          class="w-[180px]!"
          :popper-options="{
            modifiers: [{ name: 'flip', enabled: false }]
          }"
          @change="onSearch"
        >
          <el-option label="全部" value="" />
          <el-option
            v-for="app in apps"
            :key="app.uuid"
            :label="app.name"
            :value="app.uuid"
          />
        </el-select>
      </el-form-item>

      <el-form-item>
        <el-button
          type="primary"
          :icon="useRenderIcon('ep:search')"
          :loading="loading"
          @click="onSearch"
        >
          搜索
        </el-button>
        <el-button
          :icon="useRenderIcon('ep:refresh')"
          @click="resetFormSearch(formRef)"
        >
          重置
        </el-button>
      </el-form-item>
    </el-form>

    <el-card shadow="never" class="table-wrapper mt-4">
      <div class="toolbar mb-4 px-2 overflow-x-auto whitespace-nowrap pb-2">
        <el-button
          type="primary"
          :icon="useRenderIcon('ep:plus')"
          @click="openCreate"
        >
          开通代理
        </el-button>
        <el-button
          type="success"
          :icon="useRenderIcon('ep:wallet')"
          :disabled="!selectedRow"
          @click="openRechargeDialog(selectedRow)"
        >
          代理充值
        </el-button>
        <el-button
          type="warning"
          :icon="useRenderIcon('ep:setting')"
          :disabled="!selectedRow"
          @click="openCardConfig(selectedRow)"
        >
          卡密配置
        </el-button>
        <el-button
          type="info"
          :icon="useRenderIcon('ep:key')"
          :disabled="!selectedRow"
          @click="openPermissions(selectedRow)"
        >
          权限设置
        </el-button>
      </div>

      <PureTableBar title="下级代理列表" :columns="columns" @refresh="onSearch">
        <template v-slot="{ size, dynamicColumns }">
          <pure-table
            row-key="id"
            align-whole="center"
            header-align="center"
            table-layout="auto"
            show-overflow-tooltip
            border
            :loading="loading"
            :size="size"
            :data="dataList"
            :columns="dynamicColumns"
            :header-cell-style="{
              background: 'var(--el-fill-color-light)',
              color: 'var(--el-text-color-primary)'
            }"
            class="w-full"
          >
            <template #selection="{ row }">
              <el-checkbox
                :model-value="selectedRowId === row.id"
                @change="(val: boolean) => onSelectionChange(val, row)"
              />
            </template>
            <template #operation="{ row }">
              <div class="flex items-center justify-center flex-wrap gap-y-1">
                <el-dropdown
                  class="ml-1"
                  @command="cmd => onRowCommand(cmd, row)"
                >
                  <el-button
                    class="reset-margin"
                    link
                    type="primary"
                    :size="size"
                  >
                    更多
                    <el-icon class="el-icon--right">
                      <component :is="useRenderIcon('ep:arrow-down')" />
                    </el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item command="edit"
                        >编辑信息</el-dropdown-item
                      >
                      <el-dropdown-item command="resetPwd"
                        >重置密码</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-if="row.status !== 1"
                        command="enable"
                        divided
                        >启用账号</el-dropdown-item
                      >
                      <el-dropdown-item v-else command="disable" divided
                        >禁用账号</el-dropdown-item
                      >
                      <el-dropdown-item command="delete"
                        >删除账号</el-dropdown-item
                      >
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </pure-table>
          <div class="flex mt-4 w-full overflow-x-auto">
            <div class="ml-auto shrink-0">
              <el-pagination
                v-model:current-page="pagination.currentPage"
                v-model:page-size="pagination.pageSize"
                :page-sizes="[10, 20, 30, 50, 100, 200, 500, 1000]"
                :background="true"
                layout="total, sizes, prev, pager, next, jumper"
                :total="pagination.total"
                @size-change="handleSizeChange"
                @current-change="handleCurrentChange"
              />
            </div>
          </div>
        </template>
      </PureTableBar>
    </el-card>
  </div>
</template>

<style scoped lang="scss">
:deep(.el-dropdown-menu__item i) {
  margin: 0;
}

// 操作列"更多"：去掉 focus-visible 残留的蓝色 outline
:deep(.el-dropdown:focus-visible),
:deep(.el-dropdown .el-button:focus-visible) {
  outline: none;
}

.search-form {
  :deep(.el-form-item) {
    margin-bottom: 12px;
  }
}

.toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
}
</style>
