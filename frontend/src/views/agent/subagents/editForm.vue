<script setup lang="ts">
import { ref } from "vue";
import type { FormRules } from "element-plus";

export interface FormProps {
  formInline: {
    username: string;
    app_uuids: string[];
    remark: string;
  };
  apps: Array<{
    id: number;
    uuid: string;
    name: string;
  }>;
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    username: "",
    app_uuids: [],
    remark: ""
  }),
  apps: () => []
});

const rules: FormRules = {
  app_uuids: [
    {
      required: true,
      type: "array",
      min: 1,
      message: "请至少选择一个所属应用",
      trigger: "change"
    }
  ]
};

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);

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
    <el-form-item label="代理账号" prop="username">
      <el-input :model-value="newFormInline.username" disabled />
    </el-form-item>

    <el-form-item label="所属应用" prop="app_uuids">
      <el-select
        v-model="newFormInline.app_uuids"
        multiple
        collapse-tags
        collapse-tags-tooltip
        placeholder="请选择所属应用（可多选，可删除）"
        class="w-full"
        :popper-options="{
          modifiers: [{ name: 'flip', enabled: false }]
        }"
      >
        <el-option
          v-for="app in apps"
          :key="app.uuid"
          :label="app.name"
          :value="app.uuid"
        />
      </el-select>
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
