package service

import "github.com/google/uuid"

// Фиксированные UUID для /dummyLogin: стабильны между запусками и совпадают для одной роли.
// Это требование ТЗ для автотестов сценариев владельца брони.
var (
	DummyAdminUserID = uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	DummyRegularID   = uuid.MustParse("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
)
