package master

import (
	"context"
	"encoding/json"
	"time"

	"gitee.com/taotao_today/crontab/crontab/common"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// JobMgr 任务管理器
type JobMgr struct {
	client *clientv3.Client
	kv     clientv3.KV
	lease  clientv3.Lease
}

var G_jobMgr *JobMgr

func InitJobMgr() (err error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   G_config.EtcdEndPoint,
		DialTimeout: time.Duration(G_config.EtcdDialTimeout) * time.Millisecond,
	})
	if err != nil {
		return
	}

	G_jobMgr = &JobMgr{
		client: cli,
		kv:     clientv3.NewKV(cli),
		lease:  clientv3.NewLease(cli),
	}
	return
}

func (m *JobMgr) SaveJob(job *common.Job) (oldJob *common.Job, err error) {
	// 把任务保存到/cron/jobs/任务名 -> json
	jobKey := "/cron/jobs/" + job.Name
	// 任务信息
	jobValue, err := json.Marshal(job)
	if err != nil {
		return
	}
	// 保存到etcd, 注意加上PrevKV参数
	putResp, err := m.client.KV.Put(context.TODO(), jobKey, string(jobValue), clientv3.WithPrevKV())
	if err != nil {
		return
	}

	// 如果是更新则返回旧的值
	var oldJobObj common.Job
	if putResp.PrevKv != nil {
		// 对旧值进行反序列化
		err = json.Unmarshal(putResp.PrevKv.Value, &oldJobObj)
		// 旧值非法不影响操作，新值已经put成功
		if err != nil {
			err = nil
			return
		}
		oldJob = &oldJobObj
	}
	return
}
