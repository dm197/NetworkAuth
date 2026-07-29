<script setup lang="ts">
import { ref } from "vue";
import { ElMessage } from "element-plus";
import { DocumentCopy } from "@element-plus/icons-vue";

export interface FormProps {
  formInline: {
    id?: number;
    name: string;
    version: string;
    status: number;
    download_type: number;
    download_url: string;
    card_login_enabled: number;
    recharge_enabled: number;
    key_aes: string;
    key_chacha20: string;
  };
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    name: "",
    version: "1.0.0",
    status: 1,
    download_type: 0,
    download_url: "",
    card_login_enabled: 1,
    recharge_enabled: 1,
    key_aes: "",
    key_chacha20: ""
  })
});

const newFormInline = ref(props.formInline);

function getRef() {
  return formRef.value;
}

const formRef = ref();
defineExpose({ getRef, newFormInline });

const copyText = async (text: string) => {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success("已复制");
  } catch {
    ElMessage.error("复制失败");
  }
};
</script>

<template>
  <el-form ref="formRef" :model="newFormInline" label-width="82px">
    <el-form-item
      label="应用名称"
      prop="name"
      :rules="[{ required: true, message: '请输入应用名称' }]"
    >
      <el-input
        v-model="newFormInline.name"
        clearable
        placeholder="请输入应用名称"
      />
    </el-form-item>
    <el-form-item label="应用版本" prop="version">
      <el-input
        v-model="newFormInline.version"
        clearable
        placeholder="请输入应用版本，默认1.0.0"
      />
    </el-form-item>
    <el-form-item label="应用状态" prop="status">
      <el-switch
        v-model="newFormInline.status"
        :active-value="1"
        :inactive-value="0"
        active-text="启用"
        inactive-text="禁用"
        inline-prompt
      />
    </el-form-item>
    <template v-if="newFormInline.id">
      <el-form-item label="AES密钥" prop="key_aes">
        <el-input
          v-model="newFormInline.key_aes"
          readonly
          placeholder="暂无"
          class="!w-[calc(100%-32px)]"
        >
          <template #append>
            <el-button :icon="DocumentCopy" @click="copyText(newFormInline.key_aes)" />
          </template>
        </el-input>
      </el-form-item>
      <el-form-item label="ChaCha20密钥" prop="key_chacha20">
        <el-input
          v-model="newFormInline.key_chacha20"
          readonly
          placeholder="暂无"
          class="!w-[calc(100%-32px)]"
        >
          <template #append>
            <el-button :icon="DocumentCopy" @click="copyText(newFormInline.key_chacha20)" />
          </template>
        </el-input>
      </el-form-item>
    </template>
    <el-form-item label="卡密登录" prop="card_login_enabled">
      <el-switch
        v-model="newFormInline.card_login_enabled"
        :active-value="1"
        :inactive-value="0"
        active-text="开启"
        inactive-text="关闭"
        inline-prompt
      />
      <span class="el-form-item__label ml-6" style="padding:0 12px 0 0;">卡密充值</span>
      <el-switch
        v-model="newFormInline.recharge_enabled"
        :active-value="1"
        :inactive-value="0"
        active-text="开启"
        inactive-text="关闭"
        inline-prompt
        class="ml-2"
      />
    </el-form-item>
    <el-form-item label="更新方式" prop="download_type">
      <el-radio-group v-model="newFormInline.download_type">
        <el-radio :value="0">不启用</el-radio>
        <el-radio :value="1">强制更新</el-radio>
        <el-radio :value="2">自由更新</el-radio>
      </el-radio-group>
      <div class="text-xs text-gray-400 mt-1">
        强制更新：有新版本必须更新才能继续；自由更新：提示新版本，用户可自行选择。
      </div>
    </el-form-item>
    <el-form-item
      v-if="newFormInline.download_type !== 0"
      label="下载地址"
      prop="download_url"
    >
      <el-input
        v-model="newFormInline.download_url"
        clearable
        placeholder="请输入下载/更新地址"
      />
    </el-form-item>
  </el-form>
</template>
