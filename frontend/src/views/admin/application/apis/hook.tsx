import dayjs from "dayjs";
import { message } from "@/utils/message";
import { getApiList, updateApiStatus, getApiTypes } from "@/api/admin/api";
import type { PaginationProps } from "@pureadmin/table";
import { reactive, ref, onMounted, toRaw, h } from "vue";
import { ElMessageBox } from "element-plus";
import { addDialog } from "@/components/ReDialog";
import editForm from "./form.vue";

export function useApi() {
  const form = reactive({
    api_type: ""
  });

  const dataList = ref([]);
  const apiTypes = ref([]);
  const loading = ref(true);

  const pagination = reactive<PaginationProps>({
    total: 0,
    pageSize: 30,
    currentPage: 1,
    background: true
  });

  const columns: TableColumnList = [
    {
      label: "接口编号",
      prop: "api_type",
      width: 100
    },
    {
      label: "接口类型",
      prop: "api_type_name",
      minWidth: 120
    },
    {
      label: "状态",
      prop: "status",
      width: 100,
      align: "center",
      cellRenderer: ({ row }) => (
        <el-switch
          v-model={row.status}
          active-value={1}
          inactive-value={0}
          active-text="启用"
          inactive-text="禁用"
          inline-prompt
          onChange={(val: number) => handleStatusChange(row, val)}
        />
      )
    },
    {
      label: "更新时间",
      prop: "updated_at",
      width: 160,
      formatter: ({ updated_at }) =>
        dayjs(updated_at).format("YYYY-MM-DD HH:mm:ss")
    },
    {
      label: "操作",
      fixed: "right",
      width: 120,
      slot: "operation"
    }
  ];

  async function handleStatusChange(row: any, val: number) {
    try {
      const { code, msg } = await updateApiStatus({ id: row.id, status: val });
      if (code === 0) {
        message(`已${val === 1 ? "启用" : "禁用"}接口配置`, {
          type: "success"
        });
      } else {
        row.status = val === 1 ? 0 : 1;
        message(msg || "操作失败", { type: "error" });
      }
    } catch (e) {
      row.status = val === 1 ? 0 : 1;
      message("操作失败", { type: "error" });
    }
  }

  function handleSizeChange(val: number) {
    pagination.pageSize = val;
    onSearch();
  }

  function handleCurrentChange(val: number) {
    pagination.currentPage = val;
    onSearch();
  }

  async function onSearch() {
    loading.value = true;
    const params = {
      ...toRaw(form),
      page: pagination.currentPage,
      limit: pagination.pageSize
    };

    try {
      const { data, code, count } = (await getApiList(params)) as any;
      if (code === 0) {
        dataList.value = data || [];
        pagination.total = count || 0;
      }
    } catch (e) {
      console.error(e);
    } finally {
      loading.value = false;
    }
  }

  async function fetchApiTypes() {
    try {
      const { data, code } = (await getApiTypes()) as any;
      if (code === 0 && Array.isArray(data)) {
        apiTypes.value = data.map((item: any) => ({
          value: item.value,
          label: item.name
        }));
      }
    } catch (e) {
      console.error("Failed to fetch API types:", e);
    }
  }

  const resetForm = formEl => {
    if (!formEl) return;
    formEl.resetFields();
    onSearch();
  };

  function openDialog(title = "修改接口配置", row?: any) {
    const dialogFormRef = ref();
    addDialog({
      title,
      props: {
        formInline: {
          id: row?.id ?? 0,
          api_type: row?.api_type ?? 0,
          api_type_name: row?.api_type_name ?? "",
          status: row?.status ?? 1
        }
      },
      width: "460px",
      draggable: true,
      fullscreenIcon: true,
      closeOnClickModal: false,
      contentRenderer: () => h(editForm, { ref: dialogFormRef } as any),
      footerButtons: [
        {
          label: "取消",
          text: true,
          bg: true,
          btnClick: async ({ dialog: { options, index } }) => {
            try {
              await ElMessageBox.confirm(
                `确认关闭当前表单吗？<br><span style="color:red;font-size:12px;">注意：直接关闭将不会保存已经修改的数据！</span>`,
                "提示",
                {
                  type: "warning",
                  dangerouslyUseHTMLString: true,
                  confirmButtonText: "确认",
                  cancelButtonText: "取消"
                }
              );
              options.visible = false;
            } catch (e) {
              // 用户点击了取消，不执行任何操作
            }
          }
        },
        {
          label: "保存",
          type: "primary",
          text: true,
          bg: true,
          btnClick: ({ dialog: { options, index } }) => {
            const formRef = dialogFormRef.value;
            if (!formRef) {
              handleSave();
              return;
            }
            formRef.getRef().validate(valid => {
              if (valid) {
                handleSave();
              }
            });

            async function handleSave() {
              try {
                const cur = options.props.formInline as any;
                const { code, msg } = await updateApiStatus({
                  id: cur.id,
                  status: cur.status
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
            }
          }
        }
      ]
    });
  }

  onMounted(() => {
    fetchApiTypes();
    onSearch();
  });

  return {
    form,
    loading,
    columns,
    dataList,
    apiTypes,
    pagination,
    onSearch,
    resetForm,
    openDialog,
    handleSizeChange,
    handleCurrentChange
  };
}
