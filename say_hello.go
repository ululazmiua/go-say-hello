package go_say_hello

import (
	"strconv"
)

func SayHello(name string, age int, address string) string { // ! nama awal function harus uppercase agar bisa diakses dari package lain, agar dijadikan public
	return "Hello, " + name + "!" + " saya Ulul Azmi berumur " + strconv.Itoa(age) + " tahun" + " saya tinggal di " + address + "."
}