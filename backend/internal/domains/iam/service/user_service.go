package service

import (
	"slices"
	"strings"

	"backend/internal/domains/iam/dto"
	adminmodel "backend/internal/domains/iam/model"
	identitymodel "backend/internal/domains/identity/model"
	"backend/internal/errs"
	"backend/internal/pkg/password"
)

func (s *adminService) ListUsers(query dto.UserListQuery) (dto.UserListPage, error) {
	createdFrom, createdTo, err := parseListDateRange(query.StartDate, query.EndDate)
	if err != nil {
		return dto.UserListPage{}, err
	}

	filter := adminmodel.UserListFilter{
		PageFilter:  adminmodel.PageFilter{Page: query.Page, PageSize: query.PageSize}.Normalize(),
		Status:      query.Status,
		IsSuperuser: query.IsSuperuser,
		Keyword:     strings.TrimSpace(query.Keyword),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
	}
	users, total, err := s.userRepo.List(filter)
	if err != nil {
		return dto.UserListPage{}, err
	}
	result := make([]dto.UserItem, 0, len(users))
	for _, user := range users {
		roleIDs, err := s.userRepo.ListRoleIDs(user.ID)
		if err != nil {
			return dto.UserListPage{}, err
		}
		result = append(result, toUserItem(&user, roleIDs))
	}
	return dto.UserListPage{
		List:     result,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *adminService) GetUser(id uint64) (dto.UserItem, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return dto.UserItem{}, err
	}
	if user == nil {
		return dto.UserItem{}, errs.New(errs.CodeNotFound)
	}
	roleIDs, err := s.userRepo.ListRoleIDs(user.ID)
	if err != nil {
		return dto.UserItem{}, err
	}
	return toUserItem(user, roleIDs), nil
}

func (s *adminService) CreateUser(req dto.CreateUserRequest, operatorID uint64) (dto.UserItem, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = username
	}
	if exists, err := s.userRepo.ExistsByUsername(username, 0); err != nil {
		return dto.UserItem{}, err
	} else if exists {
		return dto.UserItem{}, errs.New(errs.CodeUserAlreadyExists)
	}
	if exists, err := s.userRepo.ExistsByEmail(email, 0); err != nil {
		return dto.UserItem{}, err
	} else if exists {
		return dto.UserItem{}, errs.New(errs.CodeEmailAlreadyExists)
	}
	hash, err := password.Hash(req.Password)
	if err != nil {
		return dto.UserItem{}, err
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	// 新建用户时保留基础资源字段，避免落库默认值不明确。
	user := &identitymodel.User{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		Nickname:     nickname,
		Status:       status,
		IsSuperuser:  req.IsSuperuser,
		TotalSpace:   req.TotalSpace,
		UsedSpace:    0,
		CreatedBy:    operatorID,
		UpdatedBy:    operatorID,
	}
	if err := s.userRepo.Create(user, req.RoleIDs); err != nil {
		return dto.UserItem{}, err
	}
	return toUserItem(user, req.RoleIDs), nil
}

func (s *adminService) UpdateUser(id uint64, req dto.UpdateUserRequest, operatorID uint64) (dto.UserItem, error) {
	current, err := s.userRepo.GetByID(id)
	if err != nil {
		return dto.UserItem{}, err
	}
	if current == nil {
		return dto.UserItem{}, errs.New(errs.CodeNotFound)
	}
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = username
	}
	if exists, err := s.userRepo.ExistsByUsername(username, id); err != nil {
		return dto.UserItem{}, err
	} else if exists {
		return dto.UserItem{}, errs.New(errs.CodeUserAlreadyExists)
	}
	if exists, err := s.userRepo.ExistsByEmail(email, id); err != nil {
		return dto.UserItem{}, err
	} else if exists {
		return dto.UserItem{}, errs.New(errs.CodeEmailAlreadyExists)
	}
	passwordHash := current.PasswordHash
	if strings.TrimSpace(req.Password) != "" {
		hash, err := password.Hash(req.Password)
		if err != nil {
			return dto.UserItem{}, err
		}
		passwordHash = hash
	}
	current.Username = username
	current.Email = email
	current.PasswordHash = passwordHash
	current.Nickname = nickname
	current.Status = req.Status
	current.IsSuperuser = req.IsSuperuser
	current.TotalSpace = req.TotalSpace
	current.UsedSpace = req.UsedSpace
	current.AvatarPath = strings.TrimSpace(req.AvatarPath)
	current.UpdatedBy = operatorID
	if err := s.userRepo.Update(current, req.RoleIDs); err != nil {
		return dto.UserItem{}, err
	}
	return toUserItem(current, req.RoleIDs), nil
}

func (s *adminService) DeleteUser(id uint64) error {
	_, err := s.DeleteUsers([]uint64{id})
	return err
}

func (s *adminService) DeleteUsers(ids []uint64) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		user, err := s.userRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if user == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	if err := s.userRepo.DeleteBatch(ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *adminService) UpdateUsersStatus(ids []uint64, status int8) (int, error) {
	ids = normalizeBatchIDs(ids)
	if len(ids) == 0 || (status != 0 && status != 1) {
		return 0, errs.New(errs.CodeInvalidParams)
	}
	for _, id := range ids {
		user, err := s.userRepo.GetByID(id)
		if err != nil {
			return 0, err
		}
		if user == nil {
			return 0, errs.New(errs.CodeNotFound)
		}
	}
	if err := s.userRepo.UpdateStatusBatch(ids, status); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func normalizeBatchIDs(ids []uint64) []uint64 {
	// 批量删除前去重并过滤非法 ID，避免重复删除放大数据库操作。
	seen := make(map[uint64]struct{}, len(ids))
	result := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	slices.Sort(result)
	return result
}

func toUserItem(user *identitymodel.User, roleIDs []uint64) dto.UserItem {
	return dto.UserItem{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Nickname:    user.Nickname,
		Status:      user.Status,
		IsSuperuser: user.IsSuperuser,
		TotalSpace:  user.TotalSpace,
		UsedSpace:   user.UsedSpace,
		AvatarPath:  user.AvatarPath,
		RoleIDs:     roleIDs,
	}
}
