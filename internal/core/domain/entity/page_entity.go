package entity

type Page struct {
	Page      int //Page adalah halaman yang akan ditampilkan, misalnya jika page = 2 maka halaman yang akan ditampilkan adalah halaman ke 2.
	PerPage   int //PerPage adalah jumlah data yang akan ditampilkan pada setiap halaman.
	PageCount int //PageCount adalah jumlah total halaman.
	TotalData int //TotalData adalah jumlah total data.
	First     int //First adalah indeks data pertama yang akan ditampilkan pada halaman tersebut.
	Last      int //Last adalah indeks data terakhir yang akan ditampilkan pada halaman tersebut.
}
