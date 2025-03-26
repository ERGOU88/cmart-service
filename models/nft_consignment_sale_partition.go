package models

type NftConsignmentSalePartition struct {
	Id          int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	SaleId      int    `json:"sale_id" xorm:"not null comment('寄售id') INT(11)"`
	ItemId      string `json:"item_id" xorm:"not null comment('藏品id') unique(nft_consignment_sale_partition_UN) VARCHAR(100)"`
	PartitionId int    `json:"partition_id" xorm:"not null comment('分区id') unique(nft_consignment_sale_partition_UN) INT(11)"`
	CreateAt    int    `json:"create_at" xorm:"not null comment('创建时间') INT(11)"`
	UpdateAt    int    `json:"update_at" xorm:"not null comment('更新时间') INT(11)"`
}
