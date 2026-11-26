package main

import "fmt"

type InfProd interface {
	MostrarInfo() string
}

type ProdBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProdBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Elec struct {
	ProdBase
	GarMeses int
}

func (e Elec) MostrarInfo() string {
	return e.ProdBase.MostrarInfo() + fmt.Sprintf(" | Garantía: %d meses", e.GarMeses)
}

type Alim struct {
	ProdBase
	FechaExp string
}

func (a Alim) MostrarInfo() string {
	return a.ProdBase.MostrarInfo() + " | Fecha de expiración: " + a.FechaExp
}

func NuevoElec(id int, nombre string, precio float64, cant int, gar int) Elec {
	return Elec{
		ProdBase: ProdBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cant,
		},
		GarMeses: gar,
	}
}

func NuevoAlim(id int, nombre string, precio float64, cant int, fechaExp string) Alim {
	return Alim{
		ProdBase: ProdBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cant,
		},
		FechaExp: fechaExp,
	}
}

type Inv struct {
	Prods []InfProd
}

func (i *Inv) AgregarProd(p InfProd) {
	i.Prods = append(i.Prods, p)
	fmt.Println("Producto agregado correctamente")
}

func (i Inv) ListarProds() {
	fmt.Println("--- LISTADO DE PRODUCTOS EN INVENTARIO ---")
	for _, p := range i.Prods {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	tienda := Inv{}

	lap := NuevoElec(1, "Laptop", 850.50, 10, 24)
	cel := NuevoElec(2, "Celular", 420.00, 15, 12)
	leche := NuevoAlim(3, "Leche", 1.25, 40, "15/12/2026")
	pan := NuevoAlim(4, "Pan", 0.50, 100, "28/11/2026")

	tienda.AgregarProd(lap)
	tienda.AgregarProd(cel)
	tienda.AgregarProd(leche)
	tienda.AgregarProd(pan)

	fmt.Println()
	tienda.ListarProds()
}
