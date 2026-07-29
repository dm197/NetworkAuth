import { reactive, ref, onMounted, h } from "vue";
import { message } from "@/utils/message";
import { addDialog } from "@/components/ReDialog";
import { ElTag, ElMessageBox } from "element-plus";
import editForm from "./form.vue";
import {
  getCardPackages,
  saveCardPackage,
  deleteCardPackage
} from "@/api/admin/cardPackage";

export function useCardPackage() {
  const dataList = ref([]);
  const loading = ref(true);

  // 分钟 → 卡值+卡类型 反算（编辑时用）
  function durationToValueUnit(duration: number): {
    value: number;
    unit: string;
  } {
    if (duration === -1) return { value: 1, unit: "permanent" };
    const units: Array<[string, number]> = [
      ["year", 525600],
      ["month", 43200],
      ["week", 10080],
      ["day", 1440],
      ["hour", 60],
      ["minute", 1]
    ];
    for (const [unit, mins] of units) {
      if (duration % mins === 0) {
        return { value: duration / mins, unit };
      }
    }
    return { value: duration, unit: "minute" };
  }

  // 分钟 → 友好显示（列表用）
  function formatDuration(duration: number): string {
    if (duration === -1) return "永久";
    const units: Array<[string, number]> = [
      ["年", 525600],
      ["月", 43200],
      ["周", 10080],
      ["天", 1440],
      ["小时", 60],
      ["分钟", 1]
    ];
    for (const [label, mins] of units) {
      if (duration % mins === 0) {
        return `${duration / mins} ${label}`;
      }
    }
    return `${duration} 分钟`;
  }

  const columns: TableColumnList = [
    { label: "ID", prop: "id", width: 70 },
    { label: "套餐名称", prop: "name", minWidth: 140 },
    {
      label: "面值",
      prop: "duration",
      minWidth: 110,
      cellRenderer: ({ row }) => formatDuration(row.duration)
    },
    { label: "排序", prop: "sort", width: 80 },
    {
      label: "状态",
      prop: "status",
      width: 90,
      cellRenderer: ({ row }) =>
        h(
          ElTag,
          { type: row.status === 1 ? "success" : "info", effect: "light" },
          () => (row.status === 1 ? "启用" : "禁用")
        )
    },
    { label: "备注", prop: "remark", minWidth: 120 },
    { label: "操作", fixed: "right", width: 160, slot: "operation" }
  ];

  async function onSearch() {
    loading.value = true;
    try {
      const { code, data } = await getCardPackages();
      if (code === 0) {
        dataList.value = data || [];
      }
    } catch (e) {
      console.error(e);
    } finally {
      loading.value = false;
    }
  }

  function openDialog(row?: any) {
    const dialogFormRef = ref();
    const isEdit = !!row;
    const dv = durationToValueUnit(row?.duration ?? 43200);
    addDialog({
      title: isEdit ? "编辑套餐" : "新增套餐",
      props: {
        formInline: {
          uuid: row?.uuid ?? "",
          name: row?.name ?? "",
          type: row?.type ?? 0,
          duration: row?.duration ?? 43200,
          duration_value: dv.value,
          duration_unit: dv.unit,
          sort: row?.sort ?? 0,
          status: row?.status ?? 1,
          remark: row?.remark ?? ""
        }
      },
      width: "520px",
      draggable: true,
      closeOnClickModal: false,
      contentRenderer: () => h(editForm, { ref: dialogFormRef } as any),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => {
            options.visible = false;
          }
        },
        {
          label: "保存",
          type: "primary",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options } }) => {
            const inst = dialogFormRef.value;
            if (!inst) return;
            inst.getRef().validate(async valid => {
              if (!valid) return;
              const cur = options.props.formInline;
              try {
                const { code, msg } = await saveCardPackage({
                  uuid: cur.uuid,
                  name: cur.name,
                  type: cur.type,
                  duration: cur.duration,
                  sort: cur.sort,
                  status: cur.status,
                  remark: cur.remark
                });
                if (code === 0) {
                  message("保存成功", { type: "success" });
                  options.visible = false;
                  onSearch();
                } else {
                  message(msg || "保存失败", { type: "error" });
                }
              } catch (e) {
                console.error(e);
              }
            });
          }
        }
      ]
    });
  }

  async function handleDelete(row: any) {
    try {
      await ElMessageBox.confirm(
        `确认删除套餐「${row.name}」？已售出的卡密不受影响（面值已快照）。`,
        "提示",
        { type: "warning" }
      );
    } catch {
      return;
    }
    try {
      const { code, msg } = await deleteCardPackage({ uuid: row.uuid });
      if (code === 0) {
        message("删除成功", { type: "success" });
        onSearch();
      } else {
        message(msg || "删除失败", { type: "error" });
      }
    } catch (e) {
      console.error(e);
    }
  }

  onMounted(() => {
    onSearch();
  });

  return {
    loading,
    columns,
    dataList,
    onSearch,
    openDialog,
    handleDelete
  };
}
