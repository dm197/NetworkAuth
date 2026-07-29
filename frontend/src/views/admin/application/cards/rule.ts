import { reactive } from "vue";
import type { FormRules } from "element-plus";

export const formRules = reactive(<FormRules>{
  app_uuid: [{ required: true, message: "请选择所属应用", trigger: "change" }],
  count: [
    { required: true, message: "请输入生成数量", trigger: "blur" },
    {
      type: "number",
      min: 1,
      max: 10000,
      message: "生成数量需在 1 ~ 10000 之间",
      trigger: "blur"
    }
  ],
  // 面值由套餐决定
  package_uuid: [
    { required: true, message: "请选择卡密类型", trigger: "change" }
  ],
  prefix: []
});
