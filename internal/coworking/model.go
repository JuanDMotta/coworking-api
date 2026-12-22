// Package coworking permite consultar los coworkings y sus sedes.
package coworking

import "errors"

// ErrNotFound indica que el coworking no existe.
var ErrNotFound = errors.New("coworking not found")

// Coworking es una marca con una o varias sedes.
type Coworking struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Branch es una sede. Las horas se interpretan en su zona horaria.
type Branch struct {
	ID          int64  `json:"id"`
	CoworkingID int64  `json:"coworking_id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Timezone    string `json:"timezone"`
	OpeningHour int    `json:"opening_hour"`
	ClosingHour int    `json:"closing_hour"`
}
