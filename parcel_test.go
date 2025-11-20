package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"  // Для мягких утверждений
	"github.com/stretchr/testify/require" // Для строгих утверждений
	_ "modernc.org/sqlite"                // Драйвер SQLite
)

// randSource источник псевдо случайных чисел.
var randSource = rand.NewSource(time.Now().UnixNano())

// randRange использует randSource для генерации случайных чисел
var randRange = rand.New(randSource)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    randRange.Intn(10000),
		Status:    ParcelStatusRegistered,
		Address:   fmt.Sprintf("Тестовый адрес %d", randRange.Intn(1000)),
		CreatedAt: time.Now().UTC().Format(time.RFC3339), // Форматируем в строку
	}
}

// setupTestDB - вспомогательная функция, которая готовит чистую БД для каждого теста.
func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err, "Не удалось открыть базу данных для теста")

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client INTEGER NOT NULL,
		status TEXT NOT NULL,
		address TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);`
	_, err = db.Exec(createTableSQL)
	require.NoError(t, err, "Не удалось создать таблицу 'parcel'")

	return db
}

func TestMain(m *testing.M) {
	exitCode := m.Run()
	os.Exit(exitCode)
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err, "Add вернул ошибку при добавлении")
	require.NotZero(t, id, "ID должен быть ненулевым после добавления")
	parcel.Number = id

	retrievedParcel, err := store.Get(id)
	require.NoError(t, err, "Get вернул ошибку при получении добавленной посылки")
	assert.Equal(t, parcel.Number, retrievedParcel.Number, "Номер посылки не совпадает")
	assert.Equal(t, parcel.Client, retrievedParcel.Client, "ID клиента не совпадает")
	assert.Equal(t, parcel.Status, retrievedParcel.Status, "Статус не совпадает")
	assert.Equal(t, parcel.Address, retrievedParcel.Address, "Адрес не совпадает")
	assert.Equal(t, parcel.CreatedAt, retrievedParcel.CreatedAt, "Дата создания не совпадает")

	err = store.Delete(id) // Статус Registered, должно удалиться
	require.NoError(t, err, "Delete вернул ошибку при удалении")

	_, err = store.Get(id)
	assert.ErrorIs(t, err, sql.ErrNoRows, "Get должен вернуть sql.ErrNoRows после удаления")
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewParcelStore(db)

	parcel := getTestParcel() // Статус: Registered
	id, err := store.Add(parcel)
	require.NoError(t, err, "Add вернул ошибку")
	require.NotZero(t, id, "ID должен быть ненулевым")

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err, "SetAddress вернул ошибку для Registered посылки")

	retrievedParcel, err := store.Get(id)
	require.NoError(t, err, "Get вернул ошибку после SetAddress")
	assert.Equal(t, newAddress, retrievedParcel.Address, "Адрес не обновился")

	// Дополнительно: проверяем, что адрес не изменится у отправленной посылки
	_ = store.SetStatus(id, ParcelStatusSent) // Меняем статус на Sent (в Store)
	oldAddressSent := retrievedParcel.Address // Сохраняем адрес после первого обновления
	err = store.SetAddress(id, "Еще один адрес")
	// require.NoError, потому что ваша реализация возвращает nil, если статус не Registered
	require.NoError(t, err, "SetAddress для отправленной посылки не должен возвращать ошибку (просто не обновит)")
	retrievedParcelAgain, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, oldAddressSent, retrievedParcelAgain.Address, "Адрес отправленной посылки не должен был измениться")

	// Проверяем ошибку при попытке изменить адрес для несуществующей посылки
	err = store.SetAddress(9999, "Адрес несуществующей")
	assert.ErrorIs(t, err, sql.ErrNoRows, "SetAddress для несуществующей посылки должен вернуть sql.ErrNoRows") // Из SELECT status
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewParcelStore(db)

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err, "Add вернул ошибку")
	require.NotZero(t, id, "ID должен быть ненулевым")

	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err, "SetStatus вернул ошибку") // Должен пройти успешно

	retrievedParcel, err := store.Get(id)
	require.NoError(t, err, "Get вернул ошибку после SetStatus")
	assert.Equal(t, newStatus, retrievedParcel.Status, "Статус не обновился")

	err = store.SetStatus(9999, ParcelStatusDelivered)
	require.NoError(t, err, "SetStatus для несуществующей посылки не должен возвращать ошибку (по вашей логике)")

}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err, fmt.Sprintf("Add вернул ошибку для посылки %d", i))
		require.NotZero(t, id, fmt.Sprintf("ID должен быть ненулевым для посылки %d", i))

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err, "GetByClient вернул ошибку")
	assert.Len(t, storedParcels, len(parcels), "Количество полученных посылок не совпадает")

	for _, storedParcel := range storedParcels {
		expectedParcel, ok := parcelMap[storedParcel.Number]
		assert.True(t, ok, fmt.Sprintf("Посылка с ID %d не найдена в parcelMap", storedParcel.Number))

		assert.Equal(t, expectedParcel.Number, storedParcel.Number, "Номер не совпадает")
		assert.Equal(t, expectedParcel.Client, storedParcel.Client, "Клиент не совпадает")
		assert.Equal(t, expectedParcel.Status, storedParcel.Status, "Статус не совпадает")
		assert.Equal(t, expectedParcel.Address, storedParcel.Address, "Адрес не совпадает")
		assert.Equal(t, expectedParcel.CreatedAt, storedParcel.CreatedAt, "Дата создания не совпадает")
	}

	emptyParcels, err := store.GetByClient(9999)
	require.NoError(t, err, "GetByClient для клиента без посылок не должен возвращать ошибку")
	assert.Empty(t, emptyParcels, "Для клиента без посылок должен быть пустой срез")
}
