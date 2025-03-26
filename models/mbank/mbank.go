package mbank

import (
	"cmart-service/server/models"
	"cmart-service/server/util"
	"github.com/go-xorm/xorm"
	"errors"
)

type BankModel struct {
	Engine    *xorm.Session
}

type BankCardInfo struct {
	Id           int    `json:"id" xorm:"not null pk autoincr comment('id') INT(11)"`
	UserId       string `json:"user_id" xorm:"not null comment('用户id') index VARCHAR(60)"`
	BankName     string `json:"bank_name" xorm:"not null default '' comment('银行名称') unique(bank_card) VARCHAR(60)"`
	BankLogo     string `json:"bank_logo" xorm:"not null default '' comment('银行logo') VARCHAR(128)"`
	Abbreviation string `json:"abbreviation" xorm:"not null default '' comment('银行英文简写 标识 例：ICBC 工商银行') VARCHAR(60)"`
	CardTailNum  string `json:"card_tail_num"`
}

func NewBankModel(engine *xorm.Session) *BankModel {
	return &BankModel{
		Engine: engine,
	}
}

// 添加用户银行账户
func (m *BankModel) AddUserBankAccount(account *models.BankAccount) error {
	affected, err := m.Engine.InsertOne(account)
	if affected != 1 {
		return errors.New("add acount fail")
	}
	
	if err != nil {
		return err
	}
	
	return nil
}

func (m *BankModel) GetUserBankAccountList(userId string, offset, size int) ([]*models.BankAccount, error) {
	var list []*models.BankAccount
	if err := m.Engine.Where("user_id=? AND status=0", userId).Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}
	
	return list, nil
}

func (m *BankModel) GetUserBankAccountByCondition(condition string) (*models.BankAccount, error) {
	bankAccount := &models.BankAccount{}
	ok, err := m.Engine.Where(condition).Get(bankAccount)
	if !ok {
		return nil, nil
	}
	
	if err != nil {
		return nil, err
	}
	
	return bankAccount, nil
}


func (m *BankModel) BuildBankCardResp(info *models.BankAccount) *BankCardInfo {
	return &BankCardInfo{
		Id: info.Id,
		UserId: info.UserId,
		BankName: info.BankName,
		BankLogo: info.BankLogo,
		Abbreviation: info.Abbreviation,
		CardTailNum: util.HideBankCard(info.CardNum),
	}
}
