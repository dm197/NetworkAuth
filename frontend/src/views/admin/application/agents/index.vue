<script setup lang="ts">
import { ref } from "vue";
import { useAgent } from "./hook";
import { PureTableBar } from "@/components/RePureTableBar";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";

defineOptions({
  name: "AgentsIndex"
});

const formRef = ref();
// 当前选中的代理行（代理充值/卡密配置/权限配置 需先选中代理）
const selectedRow = ref<any>(null);
const selectedRowId = ref<number | null>(null);

const {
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
} = useAgent();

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
      openEditDialog(row);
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
          @click="openCreateDialog"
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
          @click="openCardConfigDialog(selectedRow)"
        >
          卡密配置
        </el-button>
        <el-button
          type="info"
          :icon="useRenderIcon('ep:key')"
          :disabled="!selectedRow"
          @click="openPermissionDialog(selectedRow)"
        >
          权限设置
        </el-button>
      </div>

      <PureTableBar title="代理列表" :columns="columns" @refresh="onSearch">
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
