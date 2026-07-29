<script setup lang="ts">
import { ref } from "vue";
import type { FormRules } from "element-plus";

export interface FormProps {
  formInline: {
    username: string;
    password: string;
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
    password: "",
    app_uuids: [],
    remark: ""
  }),
  apps: () => []
});

const rules: FormRules = {
  username: [
    { required: true, message: "请输入代理账号", trigger: "blur" },
    { min: 3, message: "账号至少 3 位", trigger: "blur" }
  ],
  password: [
    { required: true, message: "请输入代理密码", trigger: "blur" },
    { min: 6, message: "密码至少 6 位", trigger: "blur" }
  ],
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
    <el-form-item label="所属应用" prop="app_uuids">
      <el-select
        v-model="newFormInline.app_uuids"
        multiple
        collapse-tags
        collapse-tags-tooltip
        placeholder="请选择所属应用（可多选）"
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

    <el-form-item label="代理账号" prop="username">
      <el-input v-model="newFormInline.username" placeholder="请输入代理账号" />
    </el-form-item>

    <el-form-item label="代理密码" prop="password">
      <el-input
        v-model="newFormInline.password"
        type="password"
        show-password
        placeholder="请输入代理密码"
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
