package service

import (
	"encoding/csv"
	"os"
	"github.com/tu-usuario/senati-dashboard/internal/database"
)

func ImportarDesdeCSV(filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	// Saltar la cabecera si es necesario
	records, _ := reader.ReadAll()

	for _, record := range records[1:] {
		// Aquí mapeamos los campos del CSV a la consulta SQL
		query := `INSERT OR REPLACE INTO estudiantes (
			nombre, codigo_alumno, carrera, campus, riesgo_actual, semestre_carrera
		) VALUES (?, ?, ?, ?, ?, ?)`
		
		_, err := database.DB.Exec(query, record[0], record[1], record[2], record[3], record[4], record[13])
		if err != nil {
			return err
		}
	}
	return nil
}