<script setup lang="ts">
import { useRouter } from "vue-router";
import { message } from "@/utils/message";
import { ref, reactive, toRaw, onMounted } from "vue";
import { useEventListener } from "@vueuse/core";
import { debounce } from "@pureadmin/utils";
import type { FormInstance, FormRules } from "element-plus";
import { useAgentStoreHook } from "@/store/modules/agent";
import { useDataThemeChange } from "@/layout/hooks/useDataThemeChange";
import { useRenderIcon } from "@/components/ReIcon/src/hooks";
import { getConfig } from "@/config";
import SlideCaptcha from "@/views/admin/login/components/SlideCaptcha.vue";
import ClickCaptcha from "@/views/admin/login/components/ClickCaptcha.vue";
import { getCaptchaType } from "@/api/admin/user";

import bg from "@/assets/login/bg.png";
import illustration from "@/assets/login/illustration.svg?component";
import dayIcon from "@/assets/svg/day.svg?component";
import darkIcon from "@/assets/svg/dark.svg?component";
import Lock from "~icons/ri/lock-fill";
import User from "~icons/ri/user-3-fill";

defineOptions({
  name: "AgentLogin"
});

const router = useRouter();
const loading = ref(false);
const ruleFormRef = ref<FormInstance>();

const { dataTheme, overallStyle, dataThemeChange } = useDataThemeChange();
dataThemeChange(overallStyle.value);

const ruleForm = reactive({
  username: "",
  password: "",
  captcha: "",
  captcha_token: ""
});

const rules: FormRules = {
  username: [{ required: true, message: "请输入账号", trigger: "blur" }],
  password: [{ required: true, message: "请输入密码", trigger: "blur" }]
};

// 验证码类型：slide=滑动拼图(默认) / click=点击文字 / image=字符验证码
const captchaType = ref<"slide" | "click" | "image">("slide");
const slideRef = ref<InstanceType<typeof SlideCaptcha>>();
const clickRef = ref<InstanceType<typeof ClickCaptcha>>();

const captchaUrl = ref("/api/admin/captcha?" + new Date().getTime());
const refreshCaptcha = () => {
  captchaUrl.value = "/api/admin/captcha?" + new Date().getTime();
};

// 滑块/点击校验通过：记录一次性令牌
const onSlideSuccess = (token: string) => {
  ruleForm.captcha_token = token;
};

onMounted(() => {
  getCaptchaType()
    .then(res => {
      if (res.code === 0 && res.data?.type) {
        const t = res.data.type;
        captchaType.value =
          t === "image" ? "image" : t === "click" ? "click" : "slide";
      }
    })
    .catch(() => {
      /* 取不到则用默认(slide) */
    });
});

const onLogin = async (formEl: FormInstance | undefined) => {
  if (!formEl) return;
  if (loading.value) return;
  // 滑块/点击模式：未完成验证则提示，不发起登录
  if (
    (captchaType.value === "slide" || captchaType.value === "click") &&
    !ruleForm.captcha_token
  ) {
    message("请先完成安全验证", { type: "warning" });
    return;
  }
  loading.value = true;
  await formEl.validate(async valid => {
    if (valid) {
      useAgentStoreHook()
        .loginAgent(
          ruleForm.username,
          ruleForm.password,
          ruleForm.captcha,
          ruleForm.captcha_token
        )
        .then(() => {
          message("登录成功", { type: "success" });
          router.push("/agent/dashboard");
        })
        .catch(err => {
          if (!err.handled) {
            const errMsg = err?.response?.data?.msg;
            message(errMsg || err.message || "登录失败", { type: "error" });
          }
          // 登录失败后重置验证码
          if (captchaType.value === "image") {
            refreshCaptcha();
          } else {
            ruleForm.captcha_token = "";
            slideRef.value?.reset();
            clickRef.value?.reset();
          }
        })
        .finally(() => (loading.value = false));
    } else {
      loading.value = false;
    }
  });
};

const immediateDebounce: any = debounce(
  formRef => onLogin(formRef),
  1000,
  true
);

useEventListener(document, "keydown", (e: KeyboardEvent) => {
  if (
    ["Enter", "NumpadEnter"].includes(e.code) &&
    !loading.value &&
    // 中文输入法确认键不触发登录
    !e.isComposing &&
    e.keyCode !== 229
  ) {
    immediateDebounce(ruleFormRef.value);
  }
});

// 同步页面标题
const Title = getConfig().Title;
document.title = Title ? `代理商登录 | ${Title}` : "代理商登录";
</script>

<template>
  <div class="select-none">
    <img :src="bg" class="wave" />
    <div class="flex-c absolute right-5 top-3">
      <el-switch
        v-model="dataTheme"
        inline-prompt
        :active-icon="dayIcon"
        :inactive-icon="darkIcon"
        @change="dataThemeChange"
      />
    </div>
    <div class="login-container">
      <div class="img">
        <component :is="toRaw(illustration)" />
      </div>
      <div class="login-box">
        <div class="login-form">
          <h2 class="outline-hidden text-center">代理商登录</h2>

          <el-form
            ref="ruleFormRef"
            :model="ruleForm"
            :rules="rules"
            size="large"
          >
            <el-form-item prop="username">
              <el-input
                v-model="ruleForm.username"
                clearable
                placeholder="账号"
                :prefix-icon="useRenderIcon(User)"
              />
            </el-form-item>

            <el-form-item prop="password">
              <el-input
                v-model="ruleForm.password"
                clearable
                show-password
                placeholder="密码"
                :prefix-icon="useRenderIcon(Lock)"
              />
            </el-form-item>

            <!-- 字符(图形)验证码 -->
            <el-form-item
              v-if="captchaType === 'image'"
              prop="captcha"
              :rules="[
                {
                  required: true,
                  message: '请输入验证码',
                  trigger: 'blur'
                }
              ]"
            >
              <div class="flex w-full justify-between">
                <el-input
                  v-model="ruleForm.captcha"
                  clearable
                  placeholder="验证码"
                  class="w-[60%]"
                  @keyup.enter="onLogin(ruleFormRef)"
                />
                <img
                  :src="captchaUrl"
                  class="w-[35%] h-[40px] cursor-pointer"
                  alt="captcha"
                  @click="refreshCaptcha"
                />
              </div>
            </el-form-item>
            <!-- 滑动拼图验证码 -->
            <el-form-item v-else-if="captchaType === 'slide'">
              <SlideCaptcha ref="slideRef" @success="onSlideSuccess" />
            </el-form-item>
            <!-- 点击文字验证码 -->
            <el-form-item v-else>
              <ClickCaptcha ref="clickRef" @success="onSlideSuccess" />
            </el-form-item>

            <el-button
              class="w-full mt-4!"
              size="default"
              type="primary"
              :loading="loading"
              @click="onLogin(ruleFormRef)"
            >
              登录
            </el-button>
          </el-form>

          <div class="mt-4 text-center">
            <el-link type="primary" :underline="false" href="#/home">
              返回首页
            </el-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
@import url("@/style/login.css");
</style>
