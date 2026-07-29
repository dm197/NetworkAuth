<script setup lang="ts">
import { useRoute } from "vue-router";
import { getTopMenu } from "@/router/utils";
import { useNav } from "@/layout/hooks/useNav";
import { computed } from "vue";

defineProps({
  collapse: Boolean
});

const { title, getLogo } = useNav();
const route = useRoute();

/** logo 点击跳转路径：代理商后台与管理员不同 */
const logoPath = computed(() => {
  if (route.path.startsWith("/agent")) {
    return getTopMenu()?.path ?? "/agent/dashboard";
  }
  return getTopMenu()?.path ?? "/admin/dashboard";
});
</script>

<template>
  <div class="sidebar-logo-container" :class="{ collapses: collapse }">
    <transition name="sidebarLogoFade">
      <router-link
        v-if="collapse"
        key="collapse"
        :title="title"
        class="sidebar-logo-link"
        :to="logoPath"
      >
        <img :src="getLogo()" alt="logo" />
      </router-link>
      <router-link
        v-else
        key="expand"
        :title="title"
        class="sidebar-logo-link"
        :to="logoPath"
      >
        <span class="sidebar-title">{{ title }}</span>
      </router-link>
    </transition>
  </div>
</template>

<style lang="scss" scoped>
.sidebar-logo-container {
  position: relative;
  width: 100%;
  height: 48px;
  overflow: hidden;

  .sidebar-logo-link {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    justify-content: center;
    height: 100%;

    img {
      display: inline-block;
      height: 32px;
    }

    .sidebar-title {
      display: inline-block;
      height: 32px;
      overflow: hidden;
      text-overflow: ellipsis;
      font-size: 18px;
      font-weight: 600;
      line-height: 32px;
      color: var(--pure-theme-sub-menu-active-text);
      white-space: nowrap;
    }
  }
}
</style>
