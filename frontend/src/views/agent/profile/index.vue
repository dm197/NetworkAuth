<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { message } from "@/utils/message";
import { ElMessage } from "element-plus";
import { changeAgentPassword } from "@/api/agent";
import { useAgentStoreHook } from "@/store/modules/agent";
import PasswordStrength from "@/components/PasswordStrength.vue";

defineOptions({
  name: "AgentProfile"
});

const agentStore = useAgentStoreHook();

const profile = reactive({
  username: "",
  balance: 0,
  level: 0,
  uuid: "",
  created_at: "",
  remark: ""
});

const pwdForm = reactive({
  old_password: "",
  new_password: "",
  confirm_password: ""
});

const fetchProfile = async () => {
  try {
    await agentStore.loadProfile();
    const info = agentStore.agentInfo;
    profile.username = info?.username || "";
    profile.balance = info?.balance ?? 0;
    profile.level = info?.level ?? 0;
    profile.uuid = info?.uuid || "";
    profile.created_at = info?.created_at || "";
    profile.remark = info?.remark || "";
  } catch (error: any) {
    ElMessage.error(error.response?.data?.msg || "获取代理信息失败");
  }
};

const handleChangePassword = async () => {
  if (!pwdForm.old_password || !pwdForm.new_password) {
    message("请填写完整密码信息", { type: "warning" });
    return;
  }
  if (pwdForm.new_password !== pwdForm.confirm_password) {
    message("两次新密码不一致", { type: "warning" });
    return;
  }
  try {
    const { code, msg } = await changeAgentPassword({
      old_password: pwdForm.old_password,
      new_password: pwdForm.new_password
    });
    if (code === 0) {
      message("密码修改成功，请重新登录", { type: "success" });
      await agentStore.logoutAgent();
    } else {
      message(msg || "修改密码失败", { type: "error" });
    }
  } catch (error: any) {
    if (!error.handled) {
      message(error.response?.data?.msg || "修改密码失败", { type: "error" });
    }
  }
};

onMounted(() => {
  fetchProfile();
});
</script>

<template>
  <div>
    <el-card shadow="never">
      <template #header>
        <span class="font-bold">修改密码</span>
      </template>
      <el-form
        :model="pwdForm"
        label-width="100px"
        class="max-w-[500px] mt-4"
        @submit.prevent
      >
        <el-form-item label="当前密码" required>
          <el-input
            v-model="pwdForm.old_password"
            type="password"
            show-password
            placeholder="请输入当前密码"
          />
        </el-form-item>
        <el-form-item label="新的密码" required>
          <el-input
            v-model="pwdForm.new_password"
            type="password"
            show-password
            placeholder="请输入新的密码"
          />
          <PasswordStrength :password="pwdForm.new_password" />
        </el-form-item>
        <el-form-item label="确认密码" required>
          <el-input
            v-model="pwdForm.confirm_password"
            type="password"
            show-password
            placeholder="请确认新的密码"
          />
        </el-form-item>
        <el-form-item class="mt-6">
          <el-button type="primary" @click="handleChangePassword">
            修改密码
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>
