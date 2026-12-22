package main

// Datos de prueba. Los precios están en centavos de dólar.

const (
	timezone    = "America/Mexico_City"
	openingHour = 8
	closingHour = 20
)

type branchData struct {
	name    string
	address string
}

var (
	downtown = branchData{"Downtown", "100 Main St"}
	north    = branchData{"North", "200 North Ave"}
	south    = branchData{"South", "300 South Ave"}
)

var coworkings = []struct {
	name     string
	branches []branchData
}{
	{"Manuela Valdez", []branchData{downtown, north}},
	{"Mergamino", []branchData{downtown}},
	{"Takuba Cafe", []branchData{downtown, north, south}},
}

// spaces son los espacios que tiene cada sede.
var spaces = []struct {
	name         string
	spaceType    string
	description  string
	capacity     int
	pricePerHour int
}{
	{"Hot desk", "desk", "A shared desk in the open area.", 1, 300},
	{"Meeting room", "meeting_room", "A room with a table and a screen.", 6, 1000},
	{"Private office", "private_office", "A closed office for a small team.", 4, 1500},
}

// services son los servicios adicionales que ofrece cada sede.
var services = []struct {
	name        string
	description string
	price       int
}{
	{"Coffee", "A cup of freshly brewed coffee.", 200},
	{"Projector", "A portable projector with an HDMI cable.", 1500},
	{"Locker", "A locker for your belongings.", 500},
	{"Parking", "A parking space for one car.", 800},
}
