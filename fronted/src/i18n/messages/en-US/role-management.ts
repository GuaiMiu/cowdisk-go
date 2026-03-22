export default {
  roleManagement: {
    table: {
      columns: {
        name: 'Role',
        permissionChar: 'Permission',
        menus: 'Authorized menus',
        status: 'Status',
        actions: 'Actions',
      },
      noDescription: 'No description',
      menuFallback: 'Menu #{id}',
    },
    filters: {
      keywordPlaceholder: 'Search role name or description',
      allStatus: 'All status',
    },
    status: {
      enabled: 'Enabled',
      disabled: 'Disabled',
    },
    messages: {
      loadError: 'Failed to load roles',
      saveError: 'Failed to save role',
      updateStatusError: 'Failed to update role status',
      createSuccess: 'Role created',
      updateSuccess: 'Role updated',
      enableSuccess: 'Role enabled',
      disableSuccess: 'Role disabled',
      deleteSuccess: 'Role deleted',
      deleteSuccessDescription: 'Deleted role {name}.',
      batchDeleteSuccess: 'Roles deleted',
      batchDisableSuccess: 'Roles disabled',
      listRefreshed: 'Role list refreshed.',
    },
    confirm: {
      delete: {
        title: 'Delete role "{name}"?',
        description: 'This action cannot be undone. The authorization of role "{name}" will be removed.',
      },
      deleteSelected: {
        title: 'Delete selected roles?',
        description: 'This action cannot be undone. The selected {count} roles and their authorizations will be removed.',
      },
      disableSelected: {
        title: 'Disable selected roles?',
        description: 'This will disable {count} selected roles and they will no longer participate in authorization.',
      },
    },
    form: {
      createTitle: 'New Role',
      editTitle: 'Edit Role',
      selectAll: 'Select all',
      fields: {
        name: 'Role name',
        status: 'Status',
        description: 'Role description',
        menuIds: 'Menu authorization',
      },
      placeholders: {
        name: 'Enter role name',
        description: 'Enter role description',
      },
      validation: {
        nameRequired: 'Please enter the role name',
        nameMin: 'Role name must be at least 2 characters',
        nameMax: 'Role name must be 64 characters or fewer',
        descriptionMax: 'Role description must be 255 characters or fewer',
      },
    },
  },
}


