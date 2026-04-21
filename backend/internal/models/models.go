package models

type Estudiante struct {
	CodigoAlumno                string  `json:"codigo_alumno"`
	Nombre                      string  `json:"nombre"`
	Carrera                     string  `json:"carrera"`
	Campus                      string  `json:"campus"`
	Zonal                       string  `json:"zonal"`
	SemestreCarrera             string  `json:"semestre_carrera"`
	ModalidadEstudio            string  `json:"modalidad_estudio"`
	CondicionPagante            string  `json:"condicion_pagante"`
	RiesgoActual                string  `json:"riesgo_actual"`
	RiesgoAnterior              string  `json:"riesgo_anterior"`
	FechaCambioRiesgo           string  `json:"fecha_cambio_riesgo"`
	DiasRiesgoConstante         int     `json:"dias_riesgo_constante"`
	PorcentajeNotasDesaprobadas float64 `json:"porcentaje_notas_desaprobadas"`
	PorcentajeIncumplimiento    float64 `json:"porcentaje_incumplimiento_entregas"`
	RiesgoAsistencia            string  `json:"riesgo_asistencia"`
	RiesgoCalificaciones        string  `json:"riesgo_calificaciones"`
	RiesgoInduccion             string  `json:"riesgo_induccion"`
	UltimoAccesoBlackboard      string  `json:"ultimo_acceso_blackboard"`
	CondicionAcademica          string  `json:"condicion_academica"`
	RequiereAtencion            int     `json:"requiere_atencion"` // 1 o 0
}


type Atencion struct {
	ID                    int    `json:"id"`
	CodigoAlumno          string `json:"codigo_alumno"`
	UsuarioAtencion       string `json:"usuario_atencion"` // Nombre de la tutora
	FechaUltimaAccion     string `json:"fecha_ultima_accion"`
	UltimaAccionMarcada   string `json:"ultima_accion_marcada"`
	EntradasBitacora      int    `json:"entradas_bitacora"`
	EstudianteAtendido    int    `json:"estudiante_atendido"`
	EstudianteHaDesertado int    `json:"estudiante_ha_desertado"`
}


type DashboardData struct {
	Estudiante Estudiante `json:"estudiante"`
	Atencion   Atencion   `json:"atencion"`
}