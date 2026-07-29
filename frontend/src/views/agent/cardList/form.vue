<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { getAgentCardPackages } from "@/api/agent";

export interface FormProps {
  formInline: {
    app_uuid: string;
    prefix: string;
    length: number;
    count: number;
    package_uuid: string;
    remark: string;
  };
  apps: Array<{
    uuid: string;
    name: string;
  }>;
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    app_uuid: "",
    prefix: "",
    length: 32,
    count: 10,
    package_uuid: "",
    remark: ""
  }),
  apps: () => []
});

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);
const packages = ref<any[]>([]);

// 加载代理已启用的卡密套餐
async function loadPackages() {
  packages.value = [];
  if (!newFormInline.value.app_uuid) return;
  try {
    const { code, data } = await getAgentCardPackages({
      app_uuid: newFormInline.value.app_uuid
    });
    if (code === 0 && Array.isArray(data)) {
      packages.value = data;
    }
  } catch (e) {
    console.error(e);
  }
}

watch(
  () => newFormInline.value.app_uuid,
  (uuid, old) => {
    if (old !== undefined) newFormInline.value.package_uuid = "";
    if (uuid) loadPackages();
  },
  { immediate: true }
);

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

function packageLabel(pkg: any) {
  return `${pkg.package_name}（${formatDuration(pkg.package_duration)}）`;
}

const noPackage = computed(() => packages.value.length === 0);

function getRef() {
  return ruleFormRef.value;
}

defineExpose({ getRef });
</script>

<template>
  <el-form
    ref="ruleFormRef"
    :model="newFormInline"
    label-width="100px"
  >
    <el-form-item label="所属应用" prop="app_uuid" :rules="[{ required: true, message: '请选择应用', trigger: 'change' }]">
      <el-select
        v-model="newFormInline.app_uuid"
        placeholder="请选择所属应用"
        class="w-full"
        clearable
      >
        <el-option
          v-for="app in apps"
          :key="app.uuid"
          :label="app.name"
          :value="app.uuid"
        />
      </el-select>
    </el-form-item>

    <el-form-item label="卡密类型" prop="package_uuid" :rules="[{ required: true, message: '请选择卡密类型', trigger: 'change' }]">
      <el-select
        v-model="newFormInline.package_uuid"
        :placeholder="noPackage ? '该应用暂无可用套餐' : '请选择卡密类型'"
        :disabled="noPackage"
        class="w-full"
        clearable
      >
        <el-option
          v-for="pkg in packages"
          :key="pkg.package_uuid"
          :label="packageLabel(pkg)"
          :value="pkg.package_uuid"
        />
      </el-select>
    </el-form-item>

    <div class="flex gap-4">
      <el-form-item label="生成数量" prop="count" class="flex-1 !mr-0" :rules="[{ required: true, message: '请输入数量', trigger: 'blur' }]">
        <el-input-number
          v-model="newFormInline.count"
          :min="1"
          :max="10000"
          controls-position="right"
          class="!w-full"
        />
      </el-form-item>
      <el-form-item label="卡号长度" prop="length" class="flex-1 !mr-0">
        <el-input-number
          v-model="newFormInline.length"
          :min="8"
          :max="32"
          controls-position="right"
          class="!w-full"
        />
      </el-form-item>
    </div>

    <el-form-item label="卡号前缀" prop="prefix">
      <el-input
        v-model="newFormInline.prefix"
        placeholder="可选，如 VIP（仅字母数字，用于区分注册用户名）"
        maxlength="16"
      />
    </el-form-item>

    <el-form-item label="备注说明" prop="remark">
      <el-input
        v-model="newFormInline.remark"
        type="textarea"
        :rows="3"
        placeholder="请输入备注说明（可选）"
      />
    </el-form-item>
  </el-form>
</template>
