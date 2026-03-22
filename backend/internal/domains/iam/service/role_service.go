package service

import (
	"strings"

	"backend/internal/domains/iam/dto"
	adminmodel "backend/internal/domains/iam/model"
	adminrepo "backend/internal/domains/iam/repository"
	"backend/internal/errs"
)

func (s *adminService) ListRoles(query dto.RoleListQuery) (dto.RoleListPage, error) {
	createdFrom, createdTo, err := parseListDateRange(query.StartDate, query.EndDate)
	if err != nil {
		return dto.RoleListPage{}, err
	}

	filter := adminmodel.RoleListFilter{
		PageFilter:  adminmodel.PageFilter{Page: query.Page, PageSize: query.PageSize}.Normalize(),
		Status:      query.Status,
		Keyword:     strings.TrimSpace(query.Keyword),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
	}
	roles, total, err := s.roleRepo.List(filter)
	if err != nil {
		return dto.RoleListPage{}, err
	}
	result := make([]dto.RoleItem, 0, len(roles))
	for _, role := range roles {
		menuIDs, err := s.roleRepo.ListMenuIDs(role.ID)
		if err != nil {
			return dto.RoleListPage{}, err
		}
		result = append(result, toRoleItem(&role, menuIDs))
	}
	return dto.RoleListPage{
		List:     result,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *adminService) GetRole(id uint64) (dto.RoleItem, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return dto.RoleItem{}, err
	}
	if role == nil {
		return dto.RoleItem{}, errs.New(errs.CodeNotFound)
	}
	menuIDs, err := s.roleRepo.ListMenuIDs(role.ID)
	if err != nil {
		return dto.RoleItem{}, err
	}
	return toRoleItem(role, menuIDs), nil
}

func (s *adminService) CreateRole(req dto.CreateRoleRequest) (dto.RoleItem, error) {
	name := strings.TrimSpace(req.Name)
	if exists, err := s.roleRepo.ExistsByName(name, 0); err != nil {
		return dto.RoleItem{}, err
	} else if exists {
		return dto.RoleItem{}, errs.NewMsg(errs.CodeInvalidParams, "role name already exists")
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	role := &adminmodel.Role{
		Name:           name,
		PermissionChar: "",
		Status:         status,
		Description:    strings.TrimSpace(req.Description),
	}
	if err := s.roleRepo.Create(role, req.MenuIDs); err != nil {
		return dto.RoleItem{}, err
	}
	return toRoleItem(role, req.MenuIDs), nil
}

func (s *adminService) UpdateRole(id uint64, req dto.UpdateRoleRequest) (dto.RoleItem, error) {
	current, err := s.roleRepo.GetByID(id)
	if err != nil {
		return dto.RoleItem{}, err
	}
	if current == nil {
		return dto.RoleItem{}, errs.New(errs.CodeNotFound)
	}
	if exists, err := s.roleRepo.ExistsByName(strings.TrimSpace(req.Name), id); err != nil {
		return dto.RoleItem{}, err
	} else if exists {
		return dto.RoleItem{}, errs.NewMsg(errs.CodeInvalidParams, "role name already exists")
	}
	current.Name = strings.TrimSpace(req.Name)
	current.Status = req.Status
	current.Description = strings.TrimSpace(req.Description)
	if err := s.roleRepo.Update(current, req.MenuIDs); err != nil {
		return dto.RoleItem{}, err
	}
	return toRoleItem(current, req.MenuIDs), nil
}

func (s *adminService) DeleteRole(id uint64) error {
	_, err := s.DeleteRoles([]uint64{id})
	return err
}

func (s *adminService) DeleteRoles(ids []uint64) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		if id == adminrepo.DefaultAdminRoleID || id == adminrepo.DefaultUserRoleID {
			return 0, errs.NewMsg(errs.CodeForbidden, "built-in role cannot be deleted")
		}
		role, err := s.roleRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if role == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	if err := s.roleRepo.DeleteBatch(ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *adminService) UpdateRolesStatus(ids []uint64, status int8) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 || (status != 0 && status != 1) {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		if id == adminrepo.DefaultAdminRoleID || id == adminrepo.DefaultUserRoleID {
			return 0, errs.NewMsg(errs.CodeForbidden, "built-in role cannot be disabled")
		}
		role, err := s.roleRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if role == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	if err := s.roleRepo.UpdateStatusBatch(ids, status); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func toRoleItem(role *adminmodel.Role, menuIDs []uint64) dto.RoleItem {
	return dto.RoleItem{
		ID:             role.ID,
		Name:           role.Name,
		PermissionChar: role.PermissionChar,
		Status:         role.Status,
		Description:    role.Description,
		MenuIDs:        menuIDs,
	}
}
