package models

type Test struct {
	Id     int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	ItemId string `json:"item_id" xorm:"VARCHAR(128)"`
	Price  int    `json:"price" xorm:"INT(11)"`
}
