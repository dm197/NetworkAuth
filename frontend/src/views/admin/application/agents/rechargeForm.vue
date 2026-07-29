<script setup lang="ts">
import { ref, computed } from "vue";
import type { FormRules } from "element-plus";

export interface FormProps {
  formInline: {
    type: number; // 0充值 1扣款（与后端常量一致）
    amount: number | undefined;
    app_uuids: string[];
    remark: string;
  };
  /** 代理当前信息（只读展示） */
  agent: {
    username: string;
    balance: number;
  };
  /** 代理可选的应用列表 */
  apps: Array<{
    uuid: string;
    name: string;
  }>;
  /** 代理各应用余额 */
  appBalances?: Array<{
    app_uuid: string;
    app_name: string;
    balance: number;
  }>;
}

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    type: 0,
    amount: undefined,
    app_uuids: [],
    remark: ""
  }),
  agent: () => ({
    username: "",
    balance: 0
  }),
  apps: () => [],
  appBalances: () => []
});

const rules: FormRules = {
  type: [{ required: true, message: "请选择充值类型", trigger: "change" }],
  app_uuids: [
    {
      required: true,
      type: "array",
      min: 1,
      message: "请至少选择一个所属应用",
      trigger: "change"
    }
  ],
  amount: [
    { required: true, message: "请输入金额", trigger: "blur" },
    {
      validator: (_rule, value, callback) => {
        if (value === undefined || value === null || value <= 0) {
          callback(new Error("金额必须大于 0"));
        } else {
          callback();
        }
      },
      trigger: "blur"
    }
  ]
};

const ruleFormRef = ref();
const newFormInline = ref(props.formInline);

const isRecharge = computed(() => newFormInline.value.type === 0);

/** 选中应用的余额列表 */
const selectedAppBalances = computed(() => {
  const selected = newFormInline.value.app_uuids || [];
  if (selected.length === 0) return [];
  return selected.map(uuid => {
    const app = props.apps.find(a => a.uuid === uuid);
    const bal = props.appBalances.find(b => b.app_uuid === uuid);
    return {
      uuid,
      name: app?.name || bal?.app_name || uuid.slice(0, 8),
      balance: bal?.balance ?? 0
    };
  });
});

/** 预计操作后各应用余额 */
const previewBalances = computed(() => {
  const amount = newFormInline.value.amount || 0;
  return selectedAppBalances.value.map(item => {
    const base = item.balance;
    const after = isRecharge.value ? base + amount : base - amount;
    return { ...item, after };
  });
});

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
    <el-form-item label="代理账号">
      <el-input :model-value="agent.username" disabled />
    </el-form-item>

    <el-form-item label="总余额">
      <el-input :model-value="`¥ ${Number(agent.balance ?? 0).toFixed(2)}`" disabled />
    </el-form-item>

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

    <el-form-item v-if="selectedAppBalances.length > 0" label="应用余额">
      <div class="w-full">
        <el-table :data="previewBalances" border size="small" class="w-full">
          <el-table-column prop="name" label="应用" min-width="120" />
          <el-table-column prop="balance" label="当前余额" width="120" align="center">
            <template #default="{ row }">
              ¥ {{ Number(row.balance).toFixed(2) }}
            </template>
          </el-table-column>
          <el-table-column prop="after" label="操作后" width="120" align="center">
            <template #default="{ row }">
              <span :class="row.after < 0 ? 'text-red-500 font-bold' : ''">
                ¥ {{ Number(row.after).toFixed(2) }}
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-form-item>

    <el-form-item label="充值类型" prop="type">
      <el-radio-group v-model="newFormInline.type">
        <el-radio :value="0">充值</el-radio>
        <el-radio :value="1">扣款</el-radio>
      </el-radio-group>
    </el-form-item>

    <el-form-item :label="isRecharge ? '充值金额' : '扣款金额'" prop="amount">
      <el-input
        v-model.number="newFormInline.amount"
        type="number"
        placeholder="请输入金额"
        class="!w-full"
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
