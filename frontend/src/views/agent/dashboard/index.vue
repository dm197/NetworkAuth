<script setup lang="ts">
import { ref, onMounted } from "vue";
import { getAgentDashboard } from "@/api/agent";
import { useAgentStoreHook } from "@/store/modules/agent";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { Wallet } from "@element-plus/icons-vue";

defineOptions({
  name: "AgentDashboard"
});

const router = useRouter();
const agentStore = useAgentStoreHook();

const loading = ref(false);
const stats = ref({
  balance: 0,
  sub_agent_count: 0,
  card_record_count: 0,
  level: 0,
  username: "",
  app_uuids: ""
});
const appBalances = ref<
  Array<{ app_uuid: string; app_name: string; balance: number }>
>([]);

const fetchStats = async () => {
  loading.value = true;
  try {
    const res = await getAgentDashboard();
    if (res.code === 0 && res.data) {
      stats.value = {
        balance: res.data.balance ?? 0,
        sub_agent_count: res.data.sub_agent_count ?? 0,
        card_record_count: res.data.card_record_count ?? 0,
        level: res.data.level ?? agentStore.agentInfo?.level ?? 0,
        username: res.data.username ?? agentStore.agentInfo?.username ?? "",
        app_uuids: res.data.app_uuids ?? ""
      };
      appBalances.value = Array.isArray(res.data.app_balances)
        ? res.data.app_balances
        : [];
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "获取统计数据失败");
  } finally {
    loading.value = false;
  }
};

// 快捷入口 - 路径对应 agent.ts 路由配置
const quickLinks = [
  { label: "卡密列表", type: "primary", path: "/agent/card/list" },
  { label: "开卡记录", type: "success", path: "/agent/card/records" },
  { label: "下级代理", type: "warning", path: "/agent/subagents/list" },
  { label: "终端账号", type: "info", path: "/agent/members" },
  { label: "在线管理", type: "primary", path: "/agent/online" },
  { label: "拉黑管理", type: "success", path: "/agent/blacklist" }
] as const;

onMounted(() => {
  fetchStats();
});
</script>


<template>
  <div v-loading="loading">
    <!-- 基本信息 + 总余额 + 运行统计 -->
    <el-row :gutter="20" class="mt-4">
      <el-col :xs="24" :sm="8" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header"><span>代理信息</span></div>
          </template>
          <div class="flex justify-around items-center h-[80px]">
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                代理账号
              </div>
              <div class="text-xl font-bold text-[var(--el-color-primary)]">
                {{ stats.username || "-" }}
              </div>
            </div>
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                代理层级
              </div>
              <div class="text-xl font-bold text-[var(--el-color-success)]">
                L{{ stats.level }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="8" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header"><span>总余额</span></div>
          </template>
          <div class="flex justify-center items-center h-[80px]">
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                所有应用余额合计
              </div>
              <div class="text-3xl font-bold text-[var(--el-color-warning)]">
                ¥ {{ Number(stats.balance).toFixed(2) }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="8" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header"><span>运营统计</span></div>
          </template>
          <div class="flex justify-around items-center h-[80px]">
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                下级代理
              </div>
              <div class="text-xl font-bold text-[var(--el-color-info)]">
                {{ stats.sub_agent_count }}
              </div>
            </div>
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                开卡记录
              </div>
              <div class="text-xl font-bold text-[var(--el-color-primary)]">
                {{ stats.card_record_count }}
              </div>
            </div>
            <div class="text-center">
              <div class="text-[var(--el-text-color-secondary)] text-sm mb-1">
                授权应用
              </div>
              <div class="text-xl font-bold text-[var(--el-color-success)]">
                {{ appBalances.length }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快捷入口 -->
    <el-row :gutter="20" class="mt-4">
      <el-col :span="24">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header"><span>快捷入口</span></div>
          </template>
          <div class="flex flex-wrap gap-3">
            <el-button
              v-for="link in quickLinks"
              :key="link.path"
              :type="link.type"
              plain
              @click="router.push(link.path)"
            >
              {{ link.label }}
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 应用余额 -->
    <el-row :gutter="20" class="mt-4">
      <el-col :span="24">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header"><span>应用余额</span></div>
          </template>
          <el-row v-if="appBalances.length > 0" :gutter="16">
            <el-col
              v-for="item in appBalances"
              :key="item.app_uuid"
              :xs="24"
              :sm="12"
              :md="8"
              :lg="6"
              :xl="6"
            >
              <div class="app-balance-card">
                <div class="app-balance-name">
                  <el-icon class="mr-1"><Wallet /></el-icon>
                  {{ item.app_name || item.app_uuid.slice(0, 8) }}
                </div>
                <div class="app-balance-value">
                  ¥ {{ Number(item.balance).toFixed(2) }}
                </div>
              </div>
            </el-col>
          </el-row>
          <el-empty v-else description="暂无应用余额数据" :image-size="80" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped lang="scss">
.card-header {
  font-weight: bold;
}

.app-balance-card {
  background: linear-gradient(135deg, #f0f9ff 0%, #e0f2fe 100%);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 16px;
  transition: all 0.3s ease;
  text-align: center;

  &:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
    transform: translateY(-2px);
  }

  .app-balance-name {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .app-balance-value {
    font-size: 28px;
    font-weight: bold;
    color: var(--el-color-primary);
  }
}
</style>
