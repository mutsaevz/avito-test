package service

// NewMemoryStoreForTest возвращает in-memory Store для HTTP-тестов транспорта.
func NewMemoryStoreForTest() Store {
	return newMemoryStore()
}
