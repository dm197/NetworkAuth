<script setup lang="ts">
import { ref, computed } from "vue";

export interface FormProps {
  formInline: {
    username: string;
    permanent: boolean;
    expired_at: string;
    remark: string;
  };
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    username: "",
    permanent: false,
    expired_at: "",
    remark: ""
  })
});

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);

const isPermanent = computed(() => newFormInline.value.permanent);

function getRef() {
  return ruleFormRef.value;
}

defineExpose({ getRef, newFormInline });
</script>

<template>
  <el-form ref="ruleFormRef" :model="newFormInline" label-width="100px">
    <el-form-item label="用户名">
      <el-input v-model="newFormInline.username" disabled />
    </el-form-item>

    <el-form-item label="永久有效" prop="permanent">
      <el-switch v-model="newFormInline.permanent" />
    </el-form-item>
    <el-form-item v-if="!isPermanent" label="到期时间" prop="expired_at">
      <el-date-picker
        v-model="newFormInline.expired_at"
        type="datetime"
        value-format="YYYY-MM-DD HH:mm:ss"
        placeholder="选择到期时间"
        class="!w-full"
      />
    </el-form-item>

    <el-form-item label="备注" prop="remark">
      <el-input v-model="newFormInline.remark" type="textarea" :rows="2" />
    </el-form-item>
  </el-form>
</template>
