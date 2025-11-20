package main

import (
	"database/sql"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// добавляет новую запись
func (s ParcelStore) Add(p Parcel) (int, error) {
	query := "INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)"
	res, err := s.db.Exec(query, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	query := "SELECT number, client, status, address, created_at FROM parcel WHERE number = ?"
	row := s.db.QueryRow(query, number)

	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	// заполните срез Parcel данными из таблицы

	var res []Parcel
	query := "SELECT number, client, status, address, created_at FROM parcel WHERE client = ?"

	rows, err := s.db.Query(query, client)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		p := Parcel{}
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return res, err
		}
		res = append(res, p)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = ? WHERE number = ?", status, number)
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	strStatus := ""
	err := s.db.QueryRow("SELECT status FROM parcel WHERE number = ?", number).Scan(&strStatus)
	if err != nil {
		return err
	}

	if strStatus == ParcelStatusRegistered {
		query := "UPDATE parcel SET address = ? WHERE number = ?"
		_, err := s.db.Exec(query, address, number)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	strStatus := ""
	err := s.db.QueryRow("SELECT status FROM parcel WHERE number = ?", number).Scan(&strStatus)
	if err != nil {
		return err
	}

	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	if strStatus == ParcelStatusRegistered {
		query := "DELETE FROM parcel WHERE number = ?"
		_, err := s.db.Exec(query, number)
		if err != nil {
			return err
		}
	}

	return nil
}
