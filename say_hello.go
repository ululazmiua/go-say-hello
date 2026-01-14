package go_say_hello

func SayHello(name string) string {  // ! nama awal function harus uppercase agar bisa diakses dari package lain, agar dijadikan public
	return "Hello, " + name + "!" + "Ulul Azmi"
}