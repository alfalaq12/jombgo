package pasar

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// InsertStruct — Masukkan struct apapun ke tabel otomatis
func InsertStruct(data any) error {
	val := reflect.ValueOf(data)
	typ := reflect.TypeOf(data)

	if typ.Kind() != reflect.Struct {
		return errors.New("InsertStruct: data harus struct")
	}

	table := inferTableName(typ)

	var cols []string
	var vals []any
	var placeholders []string

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		dbTag := field.Tag.Get("db")

		if strings.ToLower(field.Name) == "id" {
			continue
		}

		col := dbTag
		if col == "" {
			col = strings.ToLower(field.Name)
		}

		cols = append(cols, col)
		vals = append(vals, val.Field(i).Interface())
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(placeholders)+1))
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		table, strings.Join(cols, ","), strings.Join(placeholders, ","))

	_, err := DB.Exec(query, vals...)
	return err
}

// FindAllStruct — Ambil semua data ke slice struct
func FindAllStruct(dest any) error {
	slice := reflect.ValueOf(dest)
	if slice.Kind() != reflect.Ptr || slice.Elem().Kind() != reflect.Slice {
		return errors.New("FindAllStruct: dest harus pointer ke slice struct")
	}

	elemType := slice.Elem().Type().Elem()
	table := inferTableName(elemType)

	rows, err := DB.Query(fmt.Sprintf("SELECT * FROM %s", table))
	if err != nil {
		return err
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	sliceElem := slice.Elem()

	for rows.Next() {
		elem := reflect.New(elemType).Elem()
		values := make([]any, len(cols))
		valuePtrs := make([]any, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		rows.Scan(valuePtrs...)

		for i, col := range cols {
			for j := 0; j < elem.NumField(); j++ {
				field := elemType.Field(j)
				dbTag := field.Tag.Get("db")
				name := strings.ToLower(field.Name)
				if strings.EqualFold(col, dbTag) || strings.EqualFold(col, name) {
					if elem.Field(j).CanSet() {
						elem.Field(j).Set(reflect.ValueOf(values[i]))
					}
				}
			}
		}
		sliceElem.Set(reflect.Append(sliceElem, elem))
	}
	return nil
}

// DeleteStruct — Hapus data berdasarkan ID
func DeleteStruct(table string, id int) error {
	_, err := DB.Exec(fmt.Sprintf("DELETE FROM %s WHERE id=$1", table), id)
	return err
}

func inferTableName(typ reflect.Type) string {
	name := typ.Name()
	if name == "" {
		name = reflect.Indirect(reflect.ValueOf(typ)).Type().Name()
	}
	return strings.ToLower(name)
}
