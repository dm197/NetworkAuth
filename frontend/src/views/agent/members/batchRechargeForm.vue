<script setup lang="ts">
import { ref, computed } from "vue";

export interface FormProps {
  formInline: {
    scope: "selected" | "all";
    app_uuid: string;
    duration_value: number;
    duration_unit: string;
    selectedNum: number;
    remark: string;
  };
  apps: any[];
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    scope: "selected",
    app_uuid: "",
    duration_value: 1,
    duration_unit: "day",
    selectedNum: 0,
    remark: ""
  }),
  apps: () => []
});

const model = ref(props.formInline);

const isPermanent = computed(
  () => model.value.duration_unit === "permanent"
);
</script>

<template>
  <el-form :model="model" label-width="90px" class="py-1">
    <el-alert
      :closable="false"
      type="info"
      show-icon
      class="mb-3"
      title="维护补偿等场景批量加时"
      description="为账号批量增加时长。永久账号会自动跳过。"
    />

    <el-form-item label="操作范围">
      <el-radio-group v-model="model.scope">
        <el-radio value="selected">
          选中账号（{{ model.selectedNum }}）
        </el-radio>
        <el-radio value="all">全体账号</el-radio>
      </el-radio-group>
    </el-form-item>

    <el-form-item v-if="model.scope === 'all'" label="限定应用">
      <el-select
        v-model="model.app_uuid"
        placeholder="全部应用"
        clearable
        class="w-full"
      >
        <el-option label="全部应用" value="" />
        <el-option
          v-for="app in apps"
          :key="app.uuid"
          :label="app.name"
          :value="app.uuid"
        />
      </el-select>
    </el-form-item>

    <el-divider content-position="left">加时长</el-divider>
    <el-row :gutter="16">
      <el-col :span="12">
        <el-form-item label="时长数值" prop="duration_value">
          <el-input-number
            v-model="model.duration_value"
            :min="0"
            :max="100000"
            :disabled="isPermanent"
            controls-position="right"
            class="!w-full"
          />
        </el-form-item>
      </el-col>
      <el-col :span="12">
        <el-form-item label="时长单位" prop="duration_unit">
          <el-select v-model="model.duration_unit" class="w-full">
            <el-option label="分" value="minute" />
            <el-option label="时" value="hour" />
            <el-option label="天" value="day" />
            <el-option label="周" value="week" />
            <el-option label="月" value="month" />
            <el-option label="年" value="year" />
            <el-option label="永久" value="permanent" />
          </el-select>
        </el-form-item>
      </el-col>
    </el-row>

    <p class="text-xs" style="color: var(--el-text-color-secondary)">
      时长填 0 表示不加时。
    </p>

    <el-form-item label="备注说明" prop="remark">
      <el-input
        v-model="model.remark"
        type="textarea"
        :rows="3"
        placeholder="请输入备注说明（可选）"
      />
    </el-form-item>
  </el-form>
</template>
