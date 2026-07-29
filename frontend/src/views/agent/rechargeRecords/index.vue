<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { message } from "@/utils/message";
import { getAgentRechargeRecords } from "@/api/agent";

defineOptions({
  name: "AgentRechargeRecords"
});

const loading = ref(false);
const dataList = ref([]);

const pagination = reactive({
  total: 0,
  pageSize: 20,
  currentPage: 1,
  background: true
});

const onSearch = async () => {
  loading.value = true;
  try {
    const { code, data, count } = await getAgentRechargeRecords({
      page: pagination.currentPage,
      limit: pagination.pageSize
    });
    if (code === 0) {
      dataList.value = data || [];
      pagination.total = count || 0;
    }
  } catch (e: any) {
    if (!e.handled) message(e.message || "获取记录失败", { type: "error" });
  } finally {
    loading.value = false;
  }
};

const handleSizeChange = (val: number) => {
  pagination.pageSize = val;
  onSearch();
};

const handleCurrentChange = (val: number) => {
  pagination.currentPage = val;
  onSearch();
};

onMounted(() => {
  onSearch();
});
</script>

<template>
  <div class="main">
    <el-card shadow="never">
      <el-table
        v-loading="loading"
        :data="dataList"
        border
        table-layout="auto"
        show-overflow-tooltip
        style="width: 100%"
        :header-cell-style="{
          background: 'var(--el-fill-color-light)',
          color: 'var(--el-text-color-primary)'
        }"
      >
        <el-table-column label="类型" width="100" align="center">
          <template #default="{ row }">
            <el-tag
              :type="row.type === 'recharge' || row.type === 1 ? 'success' : 'danger'"
              effect="light"
            >
              {{ row.type === "recharge" || row.type === 1 ? "充值" : "扣款" }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="金额" width="120" align="right">
          <template #default="{ row }">
            {{ row.amount ?? 0 }}
          </template>
        </el-table-column>
        <el-table-column label="操作后余额" width="130" align="right">
          <template #default="{ row }">
            {{ row.balance_after ?? 0 }}
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" min-width="130" />
        <el-table-column prop="remark" label="备注" min-width="200" />
        <el-table-column prop="created_at" label="时间" min-width="160" />
      </el-table>

      <div class="flex mt-4 w-full overflow-x-auto">
        <div class="ml-auto shrink-0">
          <el-pagination
            v-model:current-page="pagination.currentPage"
            v-model:page-size="pagination.pageSize"
            :page-sizes="[10, 20, 30, 50, 100]"
            :background="true"
            layout="total, sizes, prev, pager, next, jumper"
            :total="pagination.total"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </el-card>
  </div>
</template>

<style scoped lang="scss">
.main {
  width: 100%;
}
</style>
