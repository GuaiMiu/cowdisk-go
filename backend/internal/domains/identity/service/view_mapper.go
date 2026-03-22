package service

import (
	"sort"
	"strings"
	"time"

	iammodel "backend/internal/domains/iam/model"
	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
)

func toUserVO(user *authmodel.User, roleNames []string, emailSecondVerify bool) dto.UserVO {
	return dto.UserVO{
		ID:                user.ID,
		Username:          user.Username,
		Email:             user.Email,
		Nickname:          user.Nickname,
		Roles:             roleNames,
		EmailVerified:     user.EmailVerified,
		EmailSecondVerify: emailSecondVerify,
	}
}

func toUserPreferencesVO(preferences *authmodel.UserPreferences) dto.UserPreferencesVO {
	return dto.UserPreferencesVO{
		Timezone:    preferences.Timezone,
		ListDensity: preferences.ListDensity,
		DefaultHome: preferences.DefaultHome,
	}
}

func formatTimePtr(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.RFC3339)
}

func uniqueStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func buildMenuTree(items []iammodel.Menu) []dto.MenuTreeItem {
	nodes := make(map[uint64]dto.MenuTreeItem, len(items))
	children := make(map[uint64][]uint64, len(items))
	roots := make([]uint64, 0)

	for _, item := range items {
		nodes[item.ID] = dto.MenuTreeItem{
			ID:            item.ID,
			ParentID:      item.ParentID,
			Name:          item.Name,
			Type:          item.Type,
			RouteName:     item.RouteName,
			RouterPath:    item.RouterPath,
			ComponentPath: item.ComponentPath,
			Icon:          item.Icon,
			Redirect:      item.Redirect,
			Permission:    item.PermissionChar,
			Sort:          item.Sort,
			KeepAlive:     item.KeepAlive,
		}
		if item.ParentID == 0 {
			roots = append(roots, item.ID)
			continue
		}
		children[item.ParentID] = append(children[item.ParentID], item.ID)
	}

	result := make([]dto.MenuTreeItem, 0, len(roots))
	for _, rootID := range roots {
		result = append(result, buildMenuBranch(rootID, nodes, children))
	}
	sort.Slice(result, func(i int, j int) bool {
		if result[i].Sort == result[j].Sort {
			return result[i].ID < result[j].ID
		}
		return result[i].Sort < result[j].Sort
	})
	return result
}

func buildMenuBranch(menuID uint64, nodes map[uint64]dto.MenuTreeItem, children map[uint64][]uint64) dto.MenuTreeItem {
	node, ok := nodes[menuID]
	if !ok {
		return dto.MenuTreeItem{}
	}
	childIDs := children[menuID]
	if len(childIDs) == 0 {
		return node
	}

	sort.Slice(childIDs, func(i int, j int) bool {
		left := nodes[childIDs[i]]
		right := nodes[childIDs[j]]
		if left.Sort == right.Sort {
			return left.ID < right.ID
		}
		return left.Sort < right.Sort
	})

	node.Children = make([]dto.MenuTreeItem, 0, len(childIDs))
	for _, childID := range childIDs {
		child, exists := nodes[childID]
		if !exists {
			continue
		}
		node.Children = append(node.Children, buildMenuBranch(child.ID, nodes, children))
	}
	return node
}
