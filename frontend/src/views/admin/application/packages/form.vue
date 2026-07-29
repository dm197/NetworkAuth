<script setup lang="ts">
import { ref, computed, watch } from "vue";
import type { FormRules } from "element-plus";

export interface FormProps {
  formInline: {
    uuid: string;
    name: string;
    type: number;
    duration: number;
    duration_value: number;
    duration_unit: string;
    sort: number;
    status: number;
    remark: string;
  };
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    uuid: "",
    name: "",
    type: 0,
    duration: 43200,
    duration_value: 30,
    duration_unit: "day",
    sort: 0,
    status: 1,
    remark: ""
  })
});

const rules: FormRules = {
  name: [{ required: true, message: "请输入套餐名称", trigger: "blur" }]
};

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);

const isPermanent = computed(
  () => newFormInline.value.duration_unit === "permanent"
);

// 卡类型 → 分钟换算
const UNIT_MINUTES: Record<string, number> = {
  minute: 1,
  hour: 60,
  day: 1440,
  week: 10080,
  month: 43200,
  year: 525600
};

// 卡值或卡类型变化时，自动换算为分钟数写入 duration
watch(
  () => [newFormInline.value.duration_value, newFormInline.value.duration_unit],
  ([val, unit]) => {
    if (unit === "permanent") {
      newFormInline.value.duration = -1;
    } else {
      const mins = UNIT_MINUTES[unit as string] ?? 1;
      newFormInline.value.duration = (val as number) * mins;
    }
  },
  { immediate: true }
);

function getRef() {
  return ruleFormRef.value;
}

defineExpose({ getRef, newFormInline });
</script>

<template>
  <el-form
    ref="ruleFormRef"
    :model="newFormInline"
    :rules="rules"
    label-width="100px"
  >
    <el-form-item label="套餐名称" prop="name">
      <el-input v-model="newFormInline.name" placeholder="如 月卡 / 年卡" />
    </el-form-item>

    <el-form-item label="卡值" prop="duration_value">
      <el-row :gutter="16" class="w-full">
        <el-col :span="12">
          <el-input-number
            v-model="newFormInline.duration_value"
            :min="1"
            :disabled="isPermanent"
            placeholder="请输入卡值"
            controls-position="right"
            class="!w-full"
          />
        </el-col>
        <el-col :span="12">
          <el-select v-model="newFormInline.duration_unit" class="w-full">
            <el-option label="分" value="minute" />
            <el-option label="时" value="hour" />
            <el-option label="天" value="day" />
            <el-option label="周" value="week" />
            <el-option label="月" value="month" />
            <el-option label="年" value="year" />
            <el-option label="永久" value="permanent" />
          </el-select>
        </el-col>
      </el-row>
    </el-form-item>

    <el-form-item label="排序" prop="sort">
      <el-input-number
        v-model="newFormInline.sort"
        :min="0"
        controls-position="right"
      />
    </el-form-item>

    <el-form-item label="状态" prop="status">
      <el-radio-group v-model="newFormInline.status">
        <el-radio :value="0">禁用</el-radio>
        <el-radio :value="1">启用</el-radio>
      </el-radio-group>
    </el-form-item>

    <el-form-item label="备注" prop="remark">
      <el-input v-model="newFormInline.remark" type="textarea" :rows="2" />
    </el-form-item>
  </el-form>
</template>
