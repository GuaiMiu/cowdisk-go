package service

import (
	"strings"

	"backend/internal/domains/iam/dto"
	adminmodel "backend/internal/domains/iam/model"
	"backend/internal/errs"
)

func (s *adminService) ListMenus(query dto.MenuListQuery) (dto.MenuListPage, error) {
	createdFrom, createdTo, err := parseListDateRange(query.StartDate, query.EndDate)
	if err != nil {
		return dto.MenuListPage{}, err
	}

	filter := adminmodel.MenuListFilter{
		PageFilter:  adminmodel.PageFilter{Page: query.Page, PageSize: query.PageSize}.Normalize(),
		Status:      query.Status,
		Type:        query.Type,
		ParentID:    query.ParentID,
		Category:    strings.TrimSpace(query.Category),
		Keyword:     strings.TrimSpace(query.Keyword),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
	}
	menus, total, err := s.menuRepo.List(filter)
	if err != nil {
		return dto.MenuListPage{}, err
	}
	result := make([]dto.MenuItem, 0, len(menus))
	for _, menu := range menus {
		result = append(result, toMenuItem(&menu))
	}
	return dto.MenuListPage{
		List:     result,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *adminService) GetMenu(id uint64) (dto.MenuItem, error) {
	menu, err := s.menuRepo.GetByID(id)
	if err != nil {
		return dto.MenuItem{}, err
	}
	if menu == nil {
		return dto.MenuItem{}, errs.New(errs.CodeNotFound)
	}
	return toMenuItem(menu), nil
}

func (s *adminService) CreateMenu(req dto.CreateMenuRequest) (dto.MenuItem, error) {
	menu, err := s.buildMenuModel(0, req)
	if err != nil {
		return dto.MenuItem{}, err
	}
	if err := s.menuRepo.Create(menu); err != nil {
		return dto.MenuItem{}, err
	}
	return toMenuItem(menu), nil
}

func (s *adminService) UpdateMenu(id uint64, req dto.UpdateMenuRequest) (dto.MenuItem, error) {
	current, err := s.menuRepo.GetByID(id)
	if err != nil {
		return dto.MenuItem{}, err
	}
	if current == nil {
		return dto.MenuItem{}, errs.New(errs.CodeNotFound)
	}
	menu, err := s.buildMenuModel(id, dto.CreateMenuRequest(req))
	if err != nil {
		return dto.MenuItem{}, err
	}
	menu.ID = id
	if err := s.menuRepo.Update(menu); err != nil {
		return dto.MenuItem{}, err
	}
	return toMenuItem(menu), nil
}

func (s *adminService) DeleteMenu(id uint64) error {
	_, err := s.DeleteMenus([]uint64{id})
	return err
}

func (s *adminService) DeleteMenus(ids []uint64) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		menu, err := s.menuRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if menu == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	hasChildrenOutsideBatch, err := s.menuRepo.HasChildrenOutsideBatch(ids)
	if err != nil {
		return 0, err
	}
	if hasChildrenOutsideBatch {
		return 0, errs.NewMsg(errs.CodeInvalidParams, "menu has children")
	}
	if err := s.menuRepo.DeleteBatch(ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *adminService) UpdateMenusStatus(ids []uint64, status int8) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 || (status != 0 && status != 1) {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		menu, err := s.menuRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if menu == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	if err := s.menuRepo.UpdateStatusBatch(ids, status); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *adminService) buildMenuModel(id uint64, req dto.CreateMenuRequest) (*adminmodel.Menu, error) {
	routeName := strings.TrimSpace(req.RouteName)
	permission := strings.TrimSpace(req.PermissionChar)
	if exists, err := s.menuRepo.ExistsByRouteName(routeName, id); err != nil {
		return nil, err
	} else if exists {
		return nil, errs.NewMsg(errs.CodeInvalidParams, "route name already exists")
	}
	if exists, err := s.menuRepo.ExistsByPermission(permission, id); err != nil {
		return nil, err
	} else if exists {
		return nil, errs.NewMsg(errs.CodeInvalidParams, "permission already exists")
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	// 菜单模型集中在这里组装，便于统一字段清洗规则。
	return &adminmodel.Menu{
		ID:             id,
		ParentID:       req.ParentID,
		Name:           strings.TrimSpace(req.Name),
		Type:           req.Type,
		RouteName:      routeName,
		RouterPath:     strings.TrimSpace(req.RouterPath),
		ComponentPath:  strings.TrimSpace(req.ComponentPath),
		Icon:           strings.TrimSpace(req.Icon),
		Redirect:       strings.TrimSpace(req.Redirect),
		PermissionChar: permission,
		Category:       strings.TrimSpace(req.Category),
		Sort:           req.Sort,
		KeepAlive:      req.KeepAlive,
		Status:         status,
		Description:    strings.TrimSpace(req.Description),
	}, nil
}

func toMenuItem(menu *adminmodel.Menu) dto.MenuItem {
	return dto.MenuItem{
		ID:             menu.ID,
		ParentID:       menu.ParentID,
		Name:           menu.Name,
		Type:           menu.Type,
		RouteName:      menu.RouteName,
		RouterPath:     menu.RouterPath,
		ComponentPath:  menu.ComponentPath,
		Icon:           menu.Icon,
		Redirect:       menu.Redirect,
		PermissionChar: menu.PermissionChar,
		Category:       menu.Category,
		Sort:           menu.Sort,
		KeepAlive:      menu.KeepAlive,
		Status:         menu.Status,
		Description:    menu.Description,
	}
}
