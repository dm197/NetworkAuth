<script setup lang="ts">
import { reactive, ref, onMounted } from "vue";
import { PureTableBar } from "@/components/RePureTableBar";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";
import type { PaginationProps } from "@pureadmin/table";
import { getAgentCardRecords } from "@/api/admin/agent";
import { getAppsSimple } from "@/api/admin/app";
import dayjs from "dayjs";

defineOptions({
  name: "AgentRecordsIndex"
});

const formRef = ref();

const form = reactive({
  app_uuid: "",
  agent_uuid: ""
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
  { label: "代理账号", prop: "agent_username", minWidth: 130 },
  { label: "应用名称", prop: "app_name", minWidth: 130 },
  { label: "卡密UUID", prop: "card_uuid", minWidth: 200 },
  { label: "套餐ID", prop: "card_package_id", width: 90 },
  {
    label: "扣除金额",
    prop: "amount",
    minWidth: 110,
    cellRenderer: ({ row }) =>
      `¥ ${Number(row.amount ?? 0).toFixed(2)}`
  },
  { label: "明细", prop: "detail", minWidth: 160 },
  {
    label: "时间",
    prop: "created_at",
    minWidth: 160,
    formatter: (row: any) =>
      row.created_at
        ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
        : "-"
  }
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
    const { code, data, count } = await getAgentCardRecords({
      page: pagination.currentPage,
      limit: pagination.pageSize,
      app_uuid: form.app_uuid,
      agent_uuid: form.agent_uuid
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

      <el-form-item label="代理" prop="agent_uuid">
        <el-input
          v-model="form.agent_uuid"
          placeholder="代理UUID/账号"
          clearable
          class="w-[180px]!"
          @keyup.enter="onSearch"
        />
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
      <PureTableBar title="开卡记录" :columns="columns" @refresh="onSearch">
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
          />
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
.search-form {
  :deep(.el-form-item) {
    margin-bottom: 12px;
  }
}
</style>
