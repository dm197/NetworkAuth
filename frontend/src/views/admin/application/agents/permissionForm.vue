<script setup lang="ts">
import { ref, computed } from "vue";

export interface PermissionItem {
  key: string;
  name: string;
  enabled: boolean;
}

export interface FormProps {
  permissions: PermissionItem[];
}

const props = withDefaults(defineProps<FormProps>(), {
  permissions: () => []
});

const ruleFormRef = ref();
const localPerms = ref<PermissionItem[]>(
  JSON.parse(JSON.stringify(props.permissions))
);

// 权限分组定义
const permGroups = [
  {
    title: "卡密权限",
    prefix: "card."
  },
  {
    title: "账号权限",
    prefix: "member."
  },
  {
    title: "下级代理权限",
    prefix: "subagent."
  }
];

// 按分组计算权限项
const groupedPerms = computed(() => {
  return permGroups.map(group => ({
    ...group,
    items: localPerms.value.filter(p => p.key.startsWith(group.prefix))
  }));
});

// 全选/全不选
function toggleGroup(group: any, val: boolean) {
  group.items.forEach((item: PermissionItem) => {
    item.enabled = val;
  });
}

function getPermissions() {
  return localPerms.value;
}

defineExpose({ getRef: () => ruleFormRef.value, getPermissions });
</script>

<template>
  <el-form ref="ruleFormRef" label-width="0">
    <div
      v-if="localPerms.length === 0"
      class="text-center py-8"
      style="color: var(--el-text-color-secondary)"
    >
      暂无可配置的权限项
    </div>

    <div v-else class="perm-groups">
      <fieldset
        v-for="group in groupedPerms"
        v-show="group.items.length > 0"
        :key="group.prefix"
        class="perm-fieldset"
      >
        <legend class="perm-legend">
          <span class="legend-title">{{ group.title }}</span>
          <el-button
            link
            type="primary"
            size="small"
            class="legend-btn"
            @click="toggleGroup(group, true)"
          >
            全选
          </el-button>
          <el-button
            link
            type="info"
            size="small"
            class="legend-btn"
            @click="toggleGroup(group, false)"
          >
            清空
          </el-button>
        </legend>
        <div class="perm-grid">
          <el-checkbox
            v-for="item in group.items"
            :key="item.key"
            v-model="item.enabled"
            class="perm-item"
          >
            {{ item.name }}
          </el-checkbox>
        </div>
      </fieldset>
    </div>
  </el-form>
</template>

<style scoped lang="scss">
.perm-groups {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.perm-fieldset {
  margin: 0;
  padding: 16px 16px 12px;
  border: 1px solid var(--el-border-color);
  border-radius: 6px;
  background: var(--el-bg-color);
}

.perm-legend {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  width: auto;

  .legend-title {
    margin-right: 4px;
  }

  .legend-btn {
    --el-button-font-size: 12px;
    padding: 0 4px;
    height: auto;
  }
}

.perm-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px 8px;
  padding-top: 4px;
}

.perm-item {
  margin-right: 0;
  height: 28px;
  display: flex;
  align-items: center;
}

@media (max-width: 640px) {
  .perm-grid {
    grid-template-columns: repeat(3, 1fr);
  }
}
</style>
