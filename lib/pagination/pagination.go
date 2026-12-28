package pagination

import (
	"math"
	"portalnews/internal/core/domain/entity"
)

type PaginationInterface interface {
	AddPagination(TotalData, page, perPage int) (*entity.Page, error)
}

type Options struct{}

// ini adalah fungsi untuk menambahkan pagination pada data yang diambil dari database postgresql, agar data yang ditampilkan tidak terlalu banyak dan lebih mudah dibaca oleh user.
func (o *Options) AddPagination(TotalData int, page int, perPage int) (*entity.Page, error) {
	newPage := page //newPage adalah halaman yang akan ditampilkan, jika page lebih kecil dari 1 maka newPage akan diubah menjadi 1, agar halaman yang ditampilkan tidak kurang dari 1.
	if newPage <= 0 {
		return nil, errorPage
	}

	limitdata := 10 //limitdata adalah jumlah data yang akan ditampilkan pada setiap halaman, defaultnya adalah 10, namun bisa diubah sesuai dengan kebutuhan user.
	//perPage adalah jumlah data yang akan ditampilkan pada setiap halaman, jika perPage lebih besar dari 0 maka limitdata akan diubah menjadi perPage, agar jumlah data yang ditampilkan sesuai dengan yang diinginkan oleh user.

	if perPage > 0 { //jika perPage lebih besar dari 0 maka limitdata akan diubah menjadi perPage, agar jumlah data yang ditampilkan sesuai dengan yang diinginkan oleh user.
		limitdata = perPage
	}
	totalPage := int(math.Ceil(float64(TotalData) / float64(limitdata)))
	last := (newPage * limitdata) //last untuk menghitung data terakhir yang akan ditampilkan pada halaman tersebut, misalnya jika page = 2 dan limitdata = 10 maka last = 20, artinya data terakhir yang akan ditampilkan adalah data ke 20.
	first := last - limitdata     //first untuk menghitung data pertama yang akan ditampilkan pada halaman tersebut, misalnya jika page = 2 dan limitdata = 10 maka first = 10, artinya data pertama yang akan ditampilkan adalah data ke 10.

	if TotalData < last {
		last = TotalData
	}
	zeroPage := &entity.Page{PageCount: 1, Page: newPage}

	if TotalData == 0 && newPage == 1 {
		return zeroPage, nil
	}
	if newPage > totalPage {
		return nil, errorMaxPage
	}
	pages := &entity.Page{
		Page:      newPage,
		PerPage:   limitdata,
		PageCount: totalPage,
		TotalData: TotalData,
		First:     first,
		Last:      last,
	}
	return pages, nil

}

func NewPagination() PaginationInterface {
	pagination := new(Options)
	return pagination
}
