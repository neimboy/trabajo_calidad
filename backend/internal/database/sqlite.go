package database

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"log"
)

var DB *sql.DB

func InitDB(filepath string) {
	var err error
	DB, err = sql.Open("sqlite3", filepath)
	if err != nil {
		log.Fatal(err)
	}
	createTables()
}

func createTables() {
	
	estudiantesTable := `
	CREATE TABLE IF NOT EXISTS estudiantes (
		codigo_alumno TEXT PRIMARY KEY,
		nombre TEXT,
		carrera TEXT,
		campus TEXT,
		zonal TEXT,
		semestre_carrera TEXT,
		modalidad_estudio TEXT,
		condicion_pagante TEXT,
		riesgo_actual TEXT,
		riesgo_anterior TEXT,
		fecha_cambio_riesgo TEXT,
		dias_riesgo_constante INTEGER,
		porcentaje_notas_desaprobadas REAL,
		porcentaje_incumplimiento_entregas REAL,
		riesgo_asistencia TEXT,
		riesgo_calificaciones TEXT,
		riesgo_induccion TEXT,
		ultimo_acceso_blackboard TEXT,
		condicion_academica TEXT,
		requiere_atencion INTEGER DEFAULT 0
	);`

	
	atencionesTable := `
	CREATE TABLE IF NOT EXISTS atenciones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		codigo_alumno TEXT,
		usuario_atencion TEXT, -- Aquí va el nombre de la tutora
		fecha_ultima_accion TEXT,
		ultima_accion_marcada TEXT,
		entradas_bitacora INTEGER,
		estudiante_atendido INTEGER, -- 1 = Sí, 0 = No
		estudiante_ha_desertado INTEGER,
		FOREIGN KEY(codigo_alumno) REFERENCES estudiantes(codigo_alumno)
	);`

	_, err := DB.Exec(estudiantesTable)
	if err != nil {
		log.Fatal("Error tabla estudiantes: ", err)
	}

	_, err = DB.Exec(atencionesTable)
	if err != nil {
		log.Fatal("Error tabla atenciones: ", err)
	}
}