package main

import "fmt"

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d, Nombre: %s, Precio: %.2f, Cantidad: %d", p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("%s, Garantía: %d meses", e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("%s, Fecha de expiración: %s", a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase:  ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase:    ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		FechaExpiracion: fechaExp,
	}
}

type Inventario struct {
	Productos []InformacionProducto
}

func (i *Inventario) AgregarProducto(p InformacionProducto) {
	i.Productos = append(i.Productos, p)
}

func (i Inventario) ListarProductos() {
	for _, p := range i.Productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	inventario := Inventario{}

	inventario.AgregarProducto(NuevoProductoElectronico(1, "Laptop", 850.00, 5, 12))
	inventario.AgregarProducto(NuevoProductoAlimento(2, "Leche", 1.25, 30, "2026-12-31"))

	inventario.ListarProductos()
}
