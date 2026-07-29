<template>
  <div class="password-strength" v-if="password">
    <div class="strength-bars">
      <div
        v-for="i in 4"
        :key="i"
        class="strength-bar"
        :class="{ active: i <= strength, ['level-' + strength]: true }"
      />
    </div>
    <span class="strength-text" :class="'level-' + strength">{{ strengthLabel }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{
  password: string;
}>();

const strength = computed(() => {
  const pwd = props.password;
  if (!pwd) return 0;
  let score = 0;
  // 长度
  if (pwd.length >= 6) score++;
  if (pwd.length >= 10) score++;
  // 字符类型多样性
  const hasLower = /[a-z]/.test(pwd);
  const hasUpper = /[A-Z]/.test(pwd);
  const hasNumber = /\d/.test(pwd);
  const hasSymbol = /[^a-zA-Z0-9]/.test(pwd);
  const types = [hasLower, hasUpper, hasNumber, hasSymbol].filter(Boolean).length;
  if (types >= 2) score++;
  if (types >= 3) score++;
  // 上限4
  return Math.min(score, 4);
});

const strengthLabel = computed(() => {
  const labels = ["", "极弱", "弱", "中", "强"];
  return labels[strength.value] || "";
});
</script>

<style scoped>
.password-strength {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
}
.strength-bars {
  display: flex;
  gap: 4px;
}
.strength-bar {
  width: 40px;
  height: 4px;
  border-radius: 2px;
  background: #e0e0e0;
  transition: background 0.2s;
}
.strength-bar.active.level-1 { background: #f56c6c; }
.strength-bar.active.level-2 { background: #e6a23c; }
.strength-bar.active.level-3 { background: #d4b106; }
.strength-bar.active.level-4 { background: #67c23a; }
.strength-text {
  font-size: 12px;
  color: #909399;
}
.strength-text.level-1 { color: #f56c6c; }
.strength-text.level-2 { color: #e6a23c; }
.strength-text.level-3 { color: #d4b106; }
.strength-text.level-4 { color: #67c23a; }
</style>
