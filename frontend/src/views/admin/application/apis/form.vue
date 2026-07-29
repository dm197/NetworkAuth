<script setup lang="ts">
import { ref } from "vue";

export interface FormProps {
  formInline: {
    id: number;
    api_type: number;
    api_type_name: string;
    status: number;
  };
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    id: 0,
    api_type: 0,
    api_type_name: "",
    status: 1
  })
});

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);

function getRef() {
  return ruleFormRef.value;
}

defineExpose({ getRef });
</script>

<template>
  <el-form ref="ruleFormRef" :model="newFormInline" label-width="100px">
    <el-row>
      <el-col :span="24">
        <el-form-item label="接口类型" prop="api_type_name">
          <el-input v-model="newFormInline.api_type_name" disabled />
        </el-form-item>
      </el-col>
    </el-row>

    <el-row>
      <el-col :span="24">
        <el-form-item label="状态" prop="status">
          <el-switch
            v-model="newFormInline.status"
            :active-value="1"
            :inactive-value="0"
            active-text="启用"
            inactive-text="禁用"
            inline-prompt
          />
        </el-form-item>
      </el-col>
    </el-row>
  </el-form>
</template>
