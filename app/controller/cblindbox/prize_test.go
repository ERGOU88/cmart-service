package cblindbox

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"

	"github.com/gogo/protobuf/test"
)

func TestPrize(t *test.T) {
	type ProzeConfig struct {
		rate          int64
		limit         int64
		itemId        string
		intervalStart int64 //当前区间起点
		intervalEnd   int64 //当前区间止点
		getPrizeCount int64 //已获得数量，从redis获取，不用担心并发问题，但需要解决脏读问题(redis hash key建议："blindid+item_id")
	}

	var prizes = []ProzeConfig{
		ProzeConfig{
			rate:   30,
			limit:  15,
			itemId: "ANC10001",
		},
		ProzeConfig{
			rate:   30,
			limit:  15,
			itemId: "ANC10002",
		},
		ProzeConfig{
			rate:   40,
			limit:  70,
			itemId: "ANC10003",
		},
	}
	var (
		currentTotalInterval int64 = 0
	)
	/*
		1、限制不会超出奖品限制的数量
		2、实际会缩小数量较小的奖品中奖比例，放大数量较多的奖品中奖比例
		3、未解决所有奖品都抽完了如何处理（所以理论上，奖品的总数应该大于或者等于盲盒发行量）
		如：
			奖品1限制10个，概率30%，计算最终概率为14%
			奖品2限制20个，概率30%，计算最终概率为28%
			奖品3限制30个，概率40%，计算最终概率为57%
		奖品个数对最终的中奖结果有较大影响，中奖比例会放大这种影响
	*/
	for _, prize := range prizes {
		prize.intervalStart = currentTotalInterval                   //计算当前区间起点
		interval := (prize.limit - prize.getPrizeCount) * prize.rate //（限量-已开数量)*概率=当前所剩数量(剩余数量按中奖概率比例放大)
		currentTotalInterval += interval                             //计算总区间
		prize.intervalEnd = currentTotalInterval                     //计算当前区间起点

	}
	//所有奖品已抽完
	if currentTotalInterval == 0 {
		return
	}
	resultInterval := RangeRand(0, currentTotalInterval) //随机结果
	var winPrize ProzeConfig
	//寻找奖品(依据：随机数大于等于区间起点，小于区间止点)
	for _, prize := range prizes {
		if resultInterval >= prize.intervalStart && resultInterval < prize.intervalStart {
			winPrize = prize
		}
	}
	//todo 1、更新redis中盲盒相关奖品已中数量
	fmt.Println(winPrize.itemId)
}

// 随机数
func RangeRand(min, max int64) int64 {
	if min > max {
		panic("the min is greater than max!")
	}

	if min < 0 {
		f64Min := math.Abs(float64(min))
		i64Min := int64(f64Min)
		result, _ := rand.Int(rand.Reader, big.NewInt(max+1+i64Min))

		return result.Int64() - i64Min
	} else {
		result, _ := rand.Int(rand.Reader, big.NewInt(max-min+1))
		return min + result.Int64()
	}
}
