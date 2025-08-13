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

func (s ParcelStore) Add(p Parcel) (int64, error) {
	res, err := s.db.Exec("INSERT INTO parcel (address, client, created_at, status) VALUES (:address, :client, :created_at, :status)",
		sql.Named("address", p.Address),
		sql.Named("client", p.Client),
		sql.Named("created_at", p.CreatedAt),
		sql.Named("status", p.Status))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s ParcelStore) Get(number int64) (Parcel, error) {
	row := s.db.QueryRow("SELECT address, client, created_at, number, status FROM parcel WHERE number = :number", sql.Named("number", number))

	p := Parcel{}
	err := row.Scan(&p.Address, &p.Client, &p.CreatedAt, &p.Number, &p.Status)
	if err != nil {
		return p, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query("SELECT address, client, created_at, number, status FROM parcel WHERE client = :client", sql.Named("client", client))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel

		err = rows.Scan(&p.Address, &p.Client, &p.CreatedAt, &p.Number, &p.Status)
		if err != nil {
			return nil, err
		}

		res = append(res, p)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int64, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int64, address string) error {
	if errStatus := checkStatus(s, number); errStatus != nil {
		return errStatus
	}

	_, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number",
		sql.Named("address", address),
		sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) Delete(number int64) error {
	if errStatus := checkStatus(s, number); errStatus != nil {
		// return errStatus
		return nil
	}

	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :number", sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}

func checkStatus(s ParcelStore, number int64) error {
	p, err := s.Get(number)
	if err != nil {
		return fmt.Errorf("can't get parcel status: %w", err)
	}
	if p.Status != ParcelStatusRegistered {
		return fmt.Errorf("wrong status: must be registered")
	}
	return nil
}
