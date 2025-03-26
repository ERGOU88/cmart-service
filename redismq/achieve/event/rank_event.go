package event

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models/mrank"
	"cmart-service/server/models/muser"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"errors"
	"github.com/garyburd/redigo/redis"
	"time"
)

func LoopRankEvent() {
	for !closing {
		log.Log.Infof("LoopRankEvent start")
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.RANK_EVENT, 0))
		conn.Close()
		
		if err != nil {
			log.Log.Errorf("rank_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}
		
		if len(values) < 2 {
			log.Log.Errorf("rank_trace: invalid values, len:%d, values:%+v", len(values), values)
		}
		
		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("rank_trace: value[1] unSupport type")
			continue
		}
		
		log.Log.Infof("rank_trace: rank event msg, bts:%s", string(bts))
		
		if err := RankEventConsumer(bts); err != nil {
			log.Log.Errorf("rank_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重新投递消息
			producer.PushEventMsg(bts, rdskey.RANK_EVENT)
		}
		
	}
	
}

func RankEventConsumer(bts []byte) error {
	event := protocol.Event{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("rank_trace: proto unmarshal event err:%s", err)
		return err
	}
	
	switch event.EventType {
	// 用户拉新排行榜
	case consts.EVENT_INVITE_RANK:
		if err := UserInviteRank(event); err != nil {
			return err
		}
	
	// 用户积分榜
	case consts.EVENT_POINT_RANK:
		if err := UserIntegralRank(event); err != nil {
			return err
		}
	
	// 用户幸运排行
	case consts.EVENT_LUCKY_RANK:
		if err := UserLuckyRank(event); err != nil {
			return err
		}
	
	case consts.EVENT_COLLECTION_RANK:
	
	// 代理拉新
	case consts.EVENT_PROXY_INVITE:
		if err := ProxyInviteUser(event); err != nil {
			return err
		}
	
	}
	
	return nil
}

// 代理拉新事件
func ProxyInviteUser(event protocol.Event) error {
	info := &protocol.InviteUserEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("rank_trace: proto unmarshal data err:%s", err)
		return nil
	}
	
	session := dao.AppEngine.NewSession()
	defer session.Close()
	
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("rank_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}
	
	// 添加邀请记录
	if _, err := uModel.AddInviteRecord(info.InviterId, info.InviteeId, info.InviteCode, info.Now.Format(consts.FORMAT_DATE),
		1, info.Tm); err != nil {
		// 错误 则记录日志
		log.Log.Error("rank_trace: add invite record fail, inviter:%s, invitee:%s, err:%s",
			info.InviterId, info.InviteeId, err)
		return err
	}
	
	return nil
}

// 用户拉新排行榜
func UserInviteRank(event protocol.Event) error {
	info := &protocol.InviteUserEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("rank_trace: proto unmarshal data err:%s", err)
		return nil
	}
	
	session := dao.AppEngine.NewSession()
	defer session.Close()
	
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("rank_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}
	
	// 添加邀请记录
	if _, err := uModel.AddInviteRecord(info.InviterId, info.InviteeId, info.InviteCode, info.Now.Format(consts.FORMAT_DATE),
		0, info.Tm); err != nil {
		// 错误 则记录日志
		log.Log.Error("rank_trace: add invite record fail, inviter:%s, invitee:%s, err:%s",
			info.InviterId, info.InviteeId, err)
		return err
	}
	
	UpdateInviteRank(info.InviterId, info.Tm, info.Now)
	
	return nil
}

func UpdateInviteRank(userId string, tm int, now time.Time) {
	rank := mrank.NewRankModel()
	if _, err := rank.UpdateInviteRank(userId); err != nil {
		log.Log.Errorf("rank_trace: update invite rank fail, inviterId:%s, err:%s", userId, err)
	}
	
	date := time.Unix(int64(tm), 0).Format(consts.FORMAT_DATE)
	if _, err := rank.UpdateInviteRankByDay(date, userId); err != nil {
		log.Log.Errorf("rank_trace: update invite rank by day fail, inviterId:%s, err:%s", userId, err)
	}
	
	month := time.Unix(int64(tm), 0).Format(consts.FORMAT_MONTH)
	if _, err := rank.UpdateInviteRankByMonth(month, userId); err != nil {
		log.Log.Errorf("rank_trace: update invite rank by month fail, inviterId:%s, err:%s", userId, err)
	}
	
	beginDate, endDate := util.GetWeekDay(now, 0)
	if beginDate == "" || endDate == "" {
		log.Log.Errorf("rank_trace: invalid time, now:%v, beginDate:%s, endDate:%s", now, beginDate, endDate)
		return
	}
	
	b, err := rank.HasExistInviteWeekRank(beginDate, endDate)
	if err != nil {
		log.Log.Errorf("rank_trace: has exist invite week rank fail, beginDate:%s, endDate:%s, err:%s",
			beginDate, endDate, err)
	}
	
	// 存在 则直接更新榜单数据
	if b {
		if _, err := rank.UpdateInviteRankByWeek(beginDate, endDate, userId); err != nil {
			log.Log.Errorf("rank_trace: update invite rank by week fail, beginDate:%s, endDate:%s, userId:%s, err:%s",
				beginDate, endDate, userId, err)
		}
		
	} else {
		// 生成新的拉新周榜单
		_, weekDate := util.GetBetweenDates(beginDate, endDate)
		log.Log.Infof("rank_trace: weekDate:%+v", weekDate)
		keys, err := CalWeekRankKeys(weekDate, rdskey.RANK_INVITE_DAY)
		if err == nil {
			if err := rank.InviteWeekUnionRank(beginDate, endDate, keys); err != nil {
				log.Log.Errorf("rank_trace: invite week union rank fail, begin:%s, end:%s, keys:%+v, err:%s",
					beginDate, endDate, keys, err)
			}
			
		} else {
			log.Log.Errorf("rank_trace: cal week rank keys fail, weekDate:%+v, err:%s", weekDate, err)
		}
	}
	
	
	return
}

// 用户幸运排行
func UserLuckyRank(event protocol.Event) error {
	info := &protocol.UserLuckyEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("rank_trace: proto unmarshal data err:%s", err)
		return nil
	}
	
	session := dao.AppEngine.NewSession()
	defer session.Close()
	
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("rank_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}
	
	
	UpdateLuckyRank(info.UserId, info.Score, info.Tm, info.Now)
	
	return nil
}


func UpdateLuckyRank(userId string, score int64, tm int, now time.Time) {
	rank := mrank.NewRankModel()
	if _, err := rank.UpdateLuckyRank(score, userId); err != nil {
		log.Log.Errorf("rank_trace: update invite rank fail, inviterId:%s, err:%s", userId, err)
	}
	
	date := time.Unix(int64(tm), 0).Format(consts.FORMAT_DATE)
	if _, err := rank.UpdateLuckyRankByDay(score, date, userId); err != nil {
		log.Log.Errorf("rank_trace: update lucky rank by day fail, inviterId:%s, err:%s", userId, err)
	}
	
	month := time.Unix(int64(tm), 0).Format(consts.FORMAT_MONTH)
	if _, err := rank.UpdateLuckyRankByMonth(score, month, userId); err != nil {
		log.Log.Errorf("rank_trace: update lucky rank by month fail, inviterId:%s, err:%s", userId, err)
	}
	
	beginDate, endDate := util.GetWeekDay(now, 0)
	if beginDate == "" || endDate == "" {
		log.Log.Errorf("rank_trace: invalid time, now:%v, beginDate:%s, endDate:%s", now, beginDate, endDate)
		return
	}
	log.Log.Infof("rank_trace: beginDate:%s, endDate:%s", beginDate, endDate)
	
	b, err := rank.HasExistLuckyWeekRank(beginDate, endDate)
	if err != nil {
		log.Log.Errorf("rank_trace: has exist lucky week rank fail, beginDate:%s, endDate:%s, err:%s",
			beginDate, endDate, err)
	}
	
	// 存在 则直接更新榜单数据
	if b {
		if _, err := rank.UpdateLuckyRankByWeek(score, beginDate, endDate, userId); err != nil {
			log.Log.Errorf("rank_trace: update lucky rank by week fail, beginDate:%s, endDate:%s, userId:%s, err:%s",
				beginDate, endDate, userId, err)
		}
		
	} else {
		// 生成新的幸运周榜单
		_, weekDate := util.GetBetweenDates(beginDate, endDate)
		log.Log.Infof("rank_trace: weekDate:%+v", weekDate)
		keys, err := CalWeekRankKeys(weekDate, rdskey.RANK_LUCKY_DAY)
		if err == nil {
			if err := rank.LuckyWeekUnionRank(beginDate, endDate, keys); err != nil {
				log.Log.Errorf("rank_trace: lucky week union rank fail, begin:%s, end:%s, keys:%+v, err:%s",
					beginDate, endDate, keys, err)
			}
			
		} else {
			log.Log.Errorf("rank_trace: cal week rank keys fail, weekDate:%+v, err:%s", weekDate, err)
		}
	}
	
	
	return
}

func CalWeekRankKeys(weekDate []string, key string) ([]interface{}, error) {
	if len(weekDate) == 0 {
		return nil, errors.New("invalid weekDate")
	}
	
	keys := make([]interface{}, len(weekDate))
	for index, date := range weekDate {
		ret := rdskey.MakeKey(key, date)
		keys[index] = ret
	}
	
	return keys, nil
}

// 用户积分排行
func UserIntegralRank(event protocol.Event) error {
	info := &protocol.UserIntegralEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("rank_trace: proto unmarshal data err:%s", err)
		return nil
	}
	
	session := dao.AppEngine.NewSession()
	defer session.Close()
	
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("rank_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}
	
	
	UpdateIntegralRank(info.UserId, info.Integral, info.Tm, info.Now)
	
	return nil
}


func UpdateIntegralRank(userId string, integral int64, tm int, now time.Time) {
	rank := mrank.NewRankModel()
	if _, err := rank.UpdateIntegralRank(integral, userId); err != nil {
		log.Log.Errorf("rank_trace: update integral rank fail, inviterId:%s, err:%s", userId, err)
	}
	
	date := time.Unix(int64(tm), 0).Format(consts.FORMAT_DATE)
	if _, err := rank.UpdateIntegralRankByDay(integral, date, userId); err != nil {
		log.Log.Errorf("rank_trace: update integral rank by day fail, inviterId:%s, err:%s", userId, err)
	}
	
	month := time.Unix(int64(tm), 0).Format(consts.FORMAT_MONTH)
	if _, err := rank.UpdateIntegralRankByMonth(integral, month, userId); err != nil {
		log.Log.Errorf("rank_trace: update integral rank by month fail, inviterId:%s, err:%s", userId, err)
	}
	
	beginDate, endDate := util.GetWeekDay(now, 0)
	if beginDate == "" || endDate == "" {
		log.Log.Errorf("rank_trace: invalid time, now:%v, beginDate:%s, endDate:%s", now, beginDate, endDate)
		return
	}
	log.Log.Infof("rank_trace: beginDate:%s, endDate:%s", beginDate, endDate)
	
	b, err := rank.HasExistIntegralWeekRank(beginDate, endDate)
	if err != nil {
		log.Log.Errorf("rank_trace: has exist integral week rank fail, beginDate:%s, endDate:%s, err:%s",
			beginDate, endDate, err)
	}
	
	// 存在 则直接更新榜单数据
	if b {
		if _, err := rank.UpdateIntegralRankByWeek(integral, beginDate, endDate, userId); err != nil {
			log.Log.Errorf("rank_trace: update integral rank by week fail, beginDate:%s, endDate:%s, userId:%s, err:%s",
				beginDate, endDate, userId, err)
		}
		
	} else {
		// 生成新的积分周榜单
		_, weekDate := util.GetBetweenDates(beginDate, endDate)
		log.Log.Infof("rank_trace: weekDate:%+v", weekDate)
		keys, err := CalWeekRankKeys(weekDate, rdskey.RANK_INTEGRAL_DAY)
		if err == nil {
			if err := rank.IntegralWeekUnionRank(beginDate, endDate, keys); err != nil {
				log.Log.Errorf("rank_trace: integral week union rank fail, begin:%s, end:%s, keys:%+v, err:%s",
					beginDate, endDate, keys, err)
			}
			
		} else {
			log.Log.Errorf("rank_trace: cal week rank keys fail, weekDate:%+v, err:%s", weekDate, err)
		}
	}
	
	
	return
}
