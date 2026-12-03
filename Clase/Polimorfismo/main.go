package main

import "fmt"

type Dispositivos interface {
	ChangeEstatus()
	GetEstatus() string
}

type Router struct {
	Nombre  string
	Estatus bool
}

type Server struct {
	Nombre  string
	Estatus bool
}

func (r *Router) ChangeEstatus() {
	if r.Estatus {
		r.Estatus = false
		fmt.Println("Se apago el Router", r.Nombre)
	}
	r.Estatus = true
	fmt.Println("Se encendio el Router", r.Nombre)
}

func (r *Router) GetEstatus() string {
	if r.Estatus {
		return "El router esta encendido"
	}
	return "El router esta apagado"
}

func (s *Server) ChangeEstatus() {
	if s.Estatus {
		s.Estatus = false
		fmt.Println("Se apago el Server", s.Nombre)
	}
	s.Estatus = true
	fmt.Println("Se encendio el Server", s.Nombre)
}

func (s *Server) GetEstatus() string {
	if s.Estatus {
		return "El Server esta encendido"
	}
	return "El Server esta apagado"
}

func Operar(d Dispositivos) {
	fmt.Println("Estatus Inicial:", d.GetEstatus())
	d.ChangeEstatus()
}

func main() {
	router := &Router{
		Nombre:  "Cisco",
		Estatus: false,
	}

	servidor := &Server{
		Nombre:  "SADUI",
		Estatus: true,
	}
	fmt.Println("******Router******")
	Operar(router)

	fmt.Println("******Servidor******")
	Operar(servidor)
}
