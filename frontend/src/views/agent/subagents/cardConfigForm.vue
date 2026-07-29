<script setup lang="ts">
import { ref, computed, watch } from "vue";

export interface ConfigItem {
  card_package_id: number;
  card_package_uuid: string;
  app_uuid: string;
  app_name: string;
  package_name: string;
  package_duration: number;
  market_price: number | undefined;
  agent_price: number | undefined;
  agent_price_type: number; // 0=按元 1=按折
  enabled: boolean;
}

export interface FormProps {
  configs: ConfigItem[];
}

const props = withDefaults(defineProps<FormProps>(), {
  configs: () => []
});

const ruleFormRef = ref();
const localConfigs = ref<ConfigItem[]>(
  JSON.parse(JSON.stringify(props.configs))
);

// 按应用分组
const groupedConfigs = computed(() => {
  const map = new Map<
    string,
    { app_uuid: string; app_name: string; items: ConfigItem[] }
  >();
  for (const item of localConfigs.value) {
    const key = item.app_uuid;
    if (!map.has(key)) {
      map.set(key, {
        app_uuid: key,
        app_name: item.app_name || "未知应用",
        items: []
      });
    }
    map.get(key)!.items.push(item);
  }
  return Array.from(map.values());
});

// 默认选中第一个应用 Tab
const activeTab = ref<string>("");
watch(
  groupedConfigs,
  val => {
    if (val.length > 0 && !activeTab.value) {
      activeTab.value = val[0].app_uuid;
    }
  },
  { immediate: true }
);

// 分钟 → 友好显示
function formatDuration(duration: number): string {
  if (duration === -1) return "永久";
  const units: Array<[string, number]> = [
    ["年", 525600],
    ["月", 43200],
    ["周", 10080],
    ["天", 1440],
    ["小时", 60],
    ["分钟", 1]
  ];
  for (const [label, mins] of units) {
    if (duration % mins === 0) {
      return `${duration / mins} ${label}`;
    }
  }
  return `${duration} 分钟`;
}

// 当前 Tab 全选状态
const isAllEnabled = (appUuid: string) => {
  const group = groupedConfigs.value.find(g => g.app_uuid === appUuid);
  if (!group || group.items.length === 0) return false;
  return group.items.every(item => item.enabled);
};

const isIndeterminate = (appUuid: string) => {
  const group = groupedConfigs.value.find(g => g.app_uuid === appUuid);
  if (!group || group.items.length === 0) return false;
  const checkedCount = group.items.filter(item => item.enabled).length;
  return checkedCount > 0 && checkedCount < group.items.length;
};

function toggleAllEnabled(appUuid: string, val: boolean) {
  const group = groupedConfigs.value.find(g => g.app_uuid === appUuid);
  if (!group) return;
  group.items.forEach(item => {
    item.enabled = val;
  });
}

function getConfigs() {
  return localConfigs.value.map(c => ({
    ...c,
    market_price: Number(c.market_price ?? 0),
    agent_price: Number(c.agent_price ?? 0)
  }));
}

defineExpose({ getRef: () => ruleFormRef.value, getConfigs });
</script>

<template>
  <el-form ref="ruleFormRef" label-width="0">
    <el-alert
      :closable="false"
      type="info"
      show-icon
      class="mb-3"
      title="卡密配置"
      description="按应用分别配置：勾选启用后下级代理可生成该套餐卡密。代理价支持按元（固定金额）或按折（市场价的折扣比例，1-10）两种方式。"
    />

    <div
      v-if="groupedConfigs.length === 0"
      class="text-center py-8"
      style="color: var(--el-text-color-secondary)"
    >
      暂无可配置的卡密套餐
    </div>

    <el-tabs v-else v-model="activeTab" type="border-card">
      <el-tab-pane
        v-for="group in groupedConfigs"
        :key="group.app_uuid"
        :label="group.app_name"
        :name="group.app_uuid"
      >
        <el-table
          :data="group.items"
          border
          size="small"
          row-key="card_package_id"
        >
          <el-table-column label="启用" width="70" align="center">
            <template #header>
              <el-checkbox
                :model-value="isAllEnabled(group.app_uuid)"
                :indeterminate="isIndeterminate(group.app_uuid)"
                @change="(val: boolean) => toggleAllEnabled(group.app_uuid, val)"
              />
            </template>
            <template #default="{ row }">
              <el-checkbox v-model="row.enabled" />
            </template>
          </el-table-column>
          <el-table-column label="套餐名称" min-width="120">
            <template #default="{ row }">
              {{ row.package_name }}
              <div
                class="text-xs"
                style="color: var(--el-text-color-secondary)"
              >
                {{ formatDuration(row.package_duration) }}
              </div>
            </template>
          </el-table-column>
          <el-table-column label="市场价(元)" width="130" align="center">
            <template #default="{ row }">
              <el-input
                v-model.number="row.market_price"
                type="number"
                placeholder="市场价"
                :disabled="!row.enabled"
                class="!w-full"
              />
            </template>
          </el-table-column>
          <el-table-column label="代理价类型" width="120" align="center">
            <template #default="{ row }">
              <el-select
                v-model="row.agent_price_type"
                :disabled="!row.enabled"
                :popper-options="{
                  modifiers: [{ name: 'flip', enabled: false }]
                }"
              >
                <el-option label="按元" :value="0" />
                <el-option label="按折" :value="1" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="代理价" width="130" align="center">
            <template #default="{ row }">
              <el-input
                v-model.number="row.agent_price"
                type="number"
                :placeholder="row.agent_price_type === 1 ? '1-10' : '代理价'"
                :disabled="!row.enabled"
                class="!w-full"
              />
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </el-form>
</template>
