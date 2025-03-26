package epay

// 下单
func (pay *EPay) TradePreCreate(param TradePreCreate) (results *TradePreCreateResponse, err error) {
	err = pay.doRequest("POST", param, &results)
	if err != nil {
		return results, err
	}

	return results, err
}

// 查询
func (pay *EPay) TradeQuery(param TradeQuery) (results *TradeQueryResponse, err error) {
	err = pay.doRequest("POST", param, &results)
	return results, err
}


