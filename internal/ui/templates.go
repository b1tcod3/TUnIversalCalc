package ui

import "strings"

// Template es una plantilla editable con marcadores "?" que el usuario
// recorre con Shift+Tab (estilo snippets de VSCode).
type Template struct {
	Trigger    string
	InsertText string
	Desc       string
}

// Registro de plantillas de OPERACIÓN (panel 2). Los objetos no hacen
// falta citarlos: si se omite el nombre, se opera sobre el último.
var opsRegistry = []Template{
	{Trigger: "arco", InsertText: "/arco -radio ?", Desc: "Longitud de arco: ángulo en radianes o -grados, con -radio r"},
	{Trigger: "circunferencia", InsertText: "/circunferencia ?", Desc: "Circunferencia desde centro y punto o desde el diámetro (-diametro)"},
	{Trigger: "convertir", InsertText: "/convertir -radianes ?", Desc: "Conversión de ángulos: -radianes (grados→rad) o -grados (rad→grados)"},
	{Trigger: "desarrollar", InsertText: "/desarrollar ?", Desc: "Desarrollo de productos notables"},
	{Trigger: "distancia", InsertText: "/distancia ? ?", Desc: "Distancia entre puntos o de un punto a una recta"},
	{Trigger: "ecuacionrecta", InsertText: "/ecuacionrecta ?", Desc: "Formas y características de una recta"},
	{Trigger: "factorizar", InsertText: "/factorizar ?", Desc: "Factorización de enteros, polinomios o fracciones"},
	{Trigger: "interseccion", InsertText: "/interseccion ? ?", Desc: "Intersección de dos rectas"},
	{Trigger: "lagrange", InsertText: "/lagrange ?", Desc: "Interpolación de Lagrange"},
	{Trigger: "limpiar", InsertText: "/limpiar", Desc: "Borra todo el espacio de trabajo (pide confirmación)"},
	{Trigger: "mediatriz", InsertText: "/mediatriz ?", Desc: "Mediatriz (bisectriz perpendicular) de dos puntos"},
	{Trigger: "newton", InsertText: "/newton ?", Desc: "Interpolación de Newton (diferencias divididas)"},
	{Trigger: "paralela", InsertText: "/paralela ? ?", Desc: "Recta paralela por un punto"},
	{Trigger: "perpendicular", InsertText: "/perpendicular ? ?", Desc: "Recta perpendicular por un punto"},
	{Trigger: "potencia", InsertText: "/potencia ?", Desc: "Simplificación exacta de potencias"},
	{Trigger: "puntomedio", InsertText: "/puntomedio ?", Desc: "Punto medio de dos puntos"},
	{Trigger: "radical", InsertText: "/radical ?", Desc: "Simplificación exacta de radicales"},
	{Trigger: "radicalizar", InsertText: "/radicalizar ?", Desc: "Racionalización de fracciones con raíces"},
	{Trigger: "resolver", InsertText: "/resolver ?", Desc: "Resolución exacta de ecuaciones"},
	{Trigger: "trig", InsertText: "/trig ?", Desc: "Valor exacto trigonométrico (radianes; añade -grados)"},
}

// Registro de plantillas de DECLARACIÓN (panel 1). Los objetos se nombran
// solos: /ecuacion 2x+2=0 → e1, /funcion 2x+2 → f1, /expresion x^2 → p1,
// /puntos (1,2) (3,4) → t1.
var declRegistry = []Template{
	{Trigger: "ecuacion", InsertText: "/ecuacion ?", Desc: "Ecuación (auto-e1): ej. 2x+2=0"},
	{Trigger: "expresion", InsertText: "/expresion ?", Desc: "Expresión (auto-p1): ej. x^2+1"},
	{Trigger: "funcion", InsertText: "/funcion ?", Desc: "Función (auto-f1): ej. 2x+2"},
	{Trigger: "inecuacion", InsertText: "/inecuacion ?", Desc: "Inecuación (auto-i1): ej. x^2-2x-8<0"},
	{Trigger: "limpiar", InsertText: "/limpiar", Desc: "Borra todo el espacio de trabajo (pide confirmación)"},
	{Trigger: "puntos", InsertText: "/puntos ?", Desc: "Puntos (auto-t1): ej. (1,2) (3,4)"},
	{Trigger: "recta", InsertText: "/recta ?", Desc: "Recta (auto-r1): (1,2) (3,4), (1,2) -m -3 o 2x+3y-6=0"},
}

// matchTemplate busca una plantilla por prefijo (mínimo 3 caracteres) para
// autocompletar gratis: "/lag" → lagrange.
func matchTemplate(list []Template, input string) (Template, bool) {
	s := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(input, "/")))
	if len(s) < 3 {
		return Template{}, false
	}
	for _, t := range list {
		if strings.HasPrefix(t.Trigger, s) {
			return t, true
		}
	}
	return Template{}, false
}

// HasFields indica si la plantilla aún tiene marcadores "?" por completar.
func HasFields(val string) bool {
	return strings.Contains(val, "?")
}

// JumpNextField elimina el siguiente "?" a partir de la posición del cursor
// (con wrap al inicio si no hay más adelante) y devuelve el nuevo valor con
// la posición donde colocar el cursor. No guarda estado: escanea el valor
// actual, por lo que es robusto ante ediciones y borrados.
func JumpNextField(val string, cursor int) (string, int) {
	idx := strings.Index(val[cursor:], "?")
	if idx < 0 {
		idx = strings.Index(val, "?")
		if idx < 0 {
			return val, cursor
		}
		return val[:idx] + val[idx+1:], idx
	}
	pos := cursor + idx
	return val[:pos] + val[pos+1:], pos
}
