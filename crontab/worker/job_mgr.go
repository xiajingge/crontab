package worker

import (
	"context"
	"fmt"
	"gitee.com/taotao_today/crontab/crontab/common"
	"go.etcd.io/etcd/api/v3/mvccpb"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// JobMgr 任务管理器
type JobMgr struct {
	client  *clientv3.Client
	kv      clientv3.KV
	lease   clientv3.Lease
	watcher clientv3.Watcher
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
		client:  cli,
		kv:      clientv3.NewKV(cli),
		lease:   clientv3.NewLease(cli),
		watcher: clientv3.NewWatcher(cli),
	}
	return
}

// WatchJobs 监听任务变化
func (m *JobMgr) WatchJobs() (err error) {
	// 1. 获取/cron/jobs/目录下的所有job，并获知当前集群的version
	getResp, err := m.client.Get(context.TODO(), common.JOB_SAVE_DIR, clientv3.WithPrefix())
	if err != nil {
		return
	}
	for _, kv := range getResp.Kvs {
		job, err := common.UnpackJob(kv.Value)
		if err == nil {
			// todo: 将这个job同步给schedule
			jobEvent := common.BuildJobEvent(common.JOB_EVENT_SAVE, job)
			fmt.Println(jobEvent)
			//G_scheduler.PushJobEvent(jobEvent)
		}
	}

	// 2. 从该revision向后监听变化时间
	go func() {
		var jobEvent *common.JobEvent
		// 从GET时刻的后续版本开始监听变化
		watchStartRevision := getResp.Header.Revision + 1
		// 监听/cron/jobs/目录的后续变化
		watchChan := m.watcher.Watch(context.TODO(), common.JOB_SAVE_DIR, clientv3.WithRev(watchStartRevision), clientv3.WithPrefix())
		// 处理监听时间
		for watchResp := range watchChan {
			for _, watchEvent := range watchResp.Events {
				switch watchEvent.Type {
				case mvccpb.PUT: // 任务保存事件
					job, err := common.UnpackJob(watchEvent.Kv.Value)
					if err != nil {
						continue
					}
					// 构建一个更新Event
					jobEvent = common.BuildJobEvent(common.JOB_EVENT_SAVE, job)
				case mvccpb.DELETE: // 任务被删除了
					// Delete /cron/jobs/job1
					jobName := common.ExtractJobName(string(watchEvent.Kv.Key))

					job := &common.Job{Name: jobName}

					// 构建一个删除Event
					jobEvent = common.BuildJobEvent(common.JOB_EVENT_DELETE, job)
				}
				// 变化推给scheduler
				//G_scheduler.PushJobEvent(jobEvent)
				fmt.Println(jobEvent)
			}

		}
	}()
	return
}
