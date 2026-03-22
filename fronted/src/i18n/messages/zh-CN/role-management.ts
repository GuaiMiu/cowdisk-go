export default {
  roleManagement: {
    table: {
      columns: {
        name: '角色',
        permissionChar: '权限标识',
        menus: '授权菜单',
        status: '状态',
        actions: '操作',
      },
      noDescription: '暂无描述',
      menuFallback: '菜单#{id}',
    },
    filters: {
      keywordPlaceholder: '搜索角色名或描述',
      allStatus: '全部状态',
    },
    status: {
      enabled: '启用',
      disabled: '停用',
    },
    messages: {
      loadError: '加载角色失败',
      saveError: '保存角色失败',
      updateStatusError: '更新角色状态失败',
      createSuccess: '角色已创建',
      updateSuccess: '角色已更新',
      enableSuccess: '角色已启用',
      disableSuccess: '角色已停用',
      deleteSuccess: '角色已删除',
      deleteSuccessDescription: '已删除角色 {name}。',
      batchDeleteSuccess: '角色已批量删除',
      batchDisableSuccess: '角色已批量停用',
      listRefreshed: '已刷新角色列表。',
    },
    confirm: {
      delete: {
        title: '确认删除角色「{name}」吗？',
        description: '删除后该角色下的授权关系将被移除，角色「{name}」无法恢复。',
      },
      deleteSelected: {
        title: '确认删除选中的角色吗？',
        description: '删除后角色授权关系会一起被移除，当前选中的 {count} 个角色无法恢复。',
      },
      disableSelected: {
        title: '确认停用选中的角色吗？',
        description: '将停用 {count} 个选中角色，停用后这些角色不再参与授权。',
      },
    },
    form: {
      createTitle: '新建角色',
      editTitle: '编辑角色',
      selectAll: '全选',
      fields: {
        name: '角色名称',
        status: '状态',
        description: '角色描述',
        menuIds: '菜单授权',
      },
      placeholders: {
        name: '请输入角色名称',
        description: '请输入角色描述',
      },
      validation: {
        nameRequired: '请输入角色名称',
        nameMin: '角色名称至少需要 2 个字符',
        nameMax: '角色名称不能超过 64 个字符',
        descriptionMax: '角色描述不能超过 255 个字符',
      },
    },
  },
}


