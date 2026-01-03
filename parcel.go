package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	res, err := s.db.Exec("INSERT INTO parcel (address, client, created_at, status) VALUES ($1, $2, $3, $4)", p.Address, p.Client, p.CreatedAt, p.Status)
	// верните идентификатор последней добавленной записи
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT address, client, created_at, number, status FROM parcel WHERE number = $1", number)
	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := row.Scan(&p.Address, &p.Client, &p.CreatedAt, &p.Number, &p.Status)
	if err != nil {
		fmt.Println(err)
		return p, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = $1", client)
	if err != nil {
		fmt.Println(err)
		return []Parcel{}, err
	}
	var res []Parcel
	for rows.Next() {
		var firstParcel Parcel
		err := rows.Scan(&firstParcel.Number, &firstParcel.Client, &firstParcel.Status, &firstParcel.Address, &firstParcel.CreatedAt)
		if err != nil {
			fmt.Println(err)
			return []Parcel{}, err
		}
		res = append(res, firstParcel)
	}
	// заполните срез Parcel данными из таблицы

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = $1 WHERE number = $2", status, number)
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	p, err := s.Get(number)
	if err != nil {
		return err
	}
	if p.Status != "registered" {
		return fmt.Errorf("can't change status")
	}
	_, err = s.db.Exec("UPDATE parcel SET address = $1 WHERE number = $2", address, number)
	if err != nil {
		return fmt.Errorf("error while update %w", err)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	p, err := s.Get(number)
	if err != nil {
		return err
	}
	if p.Status != "registered" {
		return fmt.Errorf("can't delete parcel")
	}
	_, err = s.db.Exec("DELETE from parcel WHERE number = $1", number)
	if err != nil {
		return fmt.Errorf("error while delete %w", err)
	}
	return nil
}
