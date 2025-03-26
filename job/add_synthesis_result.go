package job

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
)

func AddResult() {
	rds := dao.NewRedisDao()
	ok, err := rds.SETNX(rdskey.JOB_ADD_RESULT_LOCK)
	if !ok || err != nil {
		return
	}

	addResult()
}

var list = []*models.SynthesisResultRecord{
	&models.SynthesisResultRecord{ResultId: 162, ResultImg: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/1694056516865.jpeg", UserId: "20000483", ResultName: "", ResultType: 2, RelateId: "ANM20273", DestructionIds: `["21828","20560","504433","504295","503000","502818","501768","500837","499665","499660","499356","499345","499094","498643","497549","496339","495933","495832","495517","495146","493326","492755","492644","491827","491775","491435","490083","489961","489933","489306","488532","488338"]`, EntityId: 1256587, Status: 1, IsDelete: 0, Extra: `{"id":162,"activity_id":72,"result_img":"https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/1694056516865.jpeg","result_type":2,"relate_id":"ANM20273","result_name":"","min_num":1,"max_num":10000,"count":500,"rate":10000,"status":1,"create_at":1694060267,"update_at":1694060267,"title":""}`, CreateAt: 1694067469, UpdateAt: 1694067469, HasSuccess: 1, SynthesisName: "巴多拉兽"},
}

func addResult() {
	for _, item := range list {
		if _, err := dao.AppEngine.InsertOne(item); err != nil {
			log.Log.Errorf("add_job_trace: insert result fail, err:%s", err)
		}
	}
}
