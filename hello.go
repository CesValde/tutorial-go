package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"
	"time"
)

// Variables con inicializadores
var c, python, java bool
var k, j int = 1, 2

// Tipos
var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	q      complex128 = cmplx.Sqrt(-5 + 12i)
)

func add(x int, y int) int {
	return x + y
}

// si son mismo tipo de dato se omiten todos menos el ultimo
func addPro(x, y int) int {
	return x + y
}

// Una función puede devolver cualquier número de resultados. swap devuelve dos cadenas de texto.
func swap(x, y string) (string, string) {
	return y, x
}

// preuba para ver si puedo renombrar los parametros
func swapPrueba(x, y string) (string, string) {
	y = "Cesar"
	x = "Valderrama"

	return x, y
}

// retorna el valor de x, y. "naked" return.
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

// if
func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

// If con una breve declaración
// Al igual que for, la declaración if puede comenzar con una breve declaración para ejecutar antes de la condición.
// Las variables declaradas por la instrucción solo están en el alcance hasta el final del if.
func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	}
	return lim
}

// If y else
// Las variables declaradas dentro de una declaración corta if también están disponibles dentro de cualquiera de los bloques else.
func pow2(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
    // no puedes usar v aca, aunque
	return lim
}

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("La hora es", time.Now())
	fmt.Println("Mi número favorito es", rand.Intn(10))
	fmt.Printf("Ahora tienes %g problemas.\n", math.Sqrt(25))

	fmt.Println(math.Pi)
	fmt.Println(add(42, 13))
	fmt.Println(addPro(42, 13))

	// := crea la variable ( declarar la variable )
	a, b := swap("hola", "mundo")
	fmt.Println(a, b)

	// a ver si se invierten los valores
	a, b = swapPrueba("hola", "mundo")
	fmt.Println(a, b)

	fmt.Println(split(17))

	var i int
	fmt.Println(i, c, python, java)

	var cc, html, javascript = true, false, "no!"
	fmt.Println(k, j, cc, html, javascript)

	// Declaración corta de variables (solo se usa dentro de funciones)
	var z, s int = 1, 2
	k := 3
	nombre, apellido, text := true, false, "no!"
	fmt.Println(z, s, k, nombre, apellido, text)

	// %T -> tipo, %v -> valor
	// se escribre dos veces la variable para pasarla a los verbos %T, %v
	fmt.Printf("Tipo: %T Valor: %v\n", ToBe, ToBe)
	fmt.Printf("Tipo: %T Valor: %v\n", MaxInt, MaxInt)
	fmt.Printf("Tipo: %T Valor: %v\n", q, q)

	var numMax uint64 = 18446744073709551615
	fmt.Println(numMax)

	// si no tienen un valor se les da 0, false, "" por defecto
	var w int
	var f float64
	var u bool
	var t string
	// q se usa para el valor de strings
	fmt.Printf("%v %v %v %q\n", w, f, u, t)

	// Conversiones de tipo
	// La expresión T(v) convierte el valor v al tipo T.
	var num1, num2 int = 3, 4
	var num3 float64 = math.Sqrt(float64(num1*num1 + num2*num2))
	var num4 uint = uint(num3)
	fmt.Println(num1, num2, num4)

	// Inferencia de tipo
	// Al declarar una variable sin especificar un tipo explícito (ya sea utilizando la sintaxis de expresión := o var =), el tipo de variable se deduce del valor del lado derecho.
	// var i int
	// j := i -> j es int
	num5 := 3.142 // cambiame!
	fmt.Printf("v es de tipo %T\n", num5)

	// Constantes
	// Las constantes no se pueden declarar usando la sintaxis :=
	const World = "世界"
	fmt.Println("Hola", World)

	// unico bucle
	sum := 0
	fmt.Println(sum)
	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println(sum)

	// For continuo, La instrucción inicial y posterior son opcionales.
	sum = 1
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)

	// For es el while de Go.
	// En ese punto puedes soltar los puntos y coma: El while de C se escribe for en Go.
	sum = 1
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)

	// if
	fmt.Println(sqrt(2), sqrt(-4))

	// if
	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	// if else 
	fmt.Println(
		pow2(3, 2, 10),
		pow2(3, 3, 20),
	)
}
