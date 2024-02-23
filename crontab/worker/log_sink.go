package worker

import (
	"context"
	"gitee.com/taotao_today/crontab/crontab/common"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

// LogSink mongodb存储日志
type LogSink struct {
	client         *mongo.Client
	logCollection  *mongo.Collection
	logChan        chan *common.JobLog
	autoCommitChan chan *common.LogBatch
}

var (
	G_logSink *LogSink
)

func InitLogSink() (err error) {
	// 建立mongodb连接
	client, err := mongo.Connect(
		context.TODO(),
		options.Client().ApplyURI(G_config.MongodbUri),
		options.Client().SetConnectTimeout(time.Duration(G_config.MongodbConnectTimeout)*time.Millisecond))

	if err != nil {
		return
	}
	// 选择db和collection
	G_logSink = &LogSink{
		client:         client,
		logCollection:  client.Database("cron").Collection("log"),
		logChan:        make(chan *common.JobLog, 1000),
		autoCommitChan: make(chan *common.LogBatch, 1000),
	}

	// 启动一个mongodb处理协程
	go G_logSink.writeLoop()
	return
}

// 批量写入日志
func (s *LogSink) saveLogs(batch *common.LogBatch) {
	s.logCollection.InsertMany(context.TODO(), batch.Logs)
}

// 日志存储协程
func (s *LogSink) writeLoop() {
	var (
		logBatch    *common.LogBatch // 当前的批次
		commitTimer *time.Timer
	)
	for {
		select {
		case log := <-s.logChan:
			if logBatch == nil {
				logBatch = &common.LogBatch{}
				// 让这个批次超时自动提交(给1秒的时间)
				commitTimer = time.AfterFunc(
					time.Duration(G_config.JobLogCommitTimeout)*time.Millisecond,
					func(batch *common.LogBatch) func() {
						return func() {
							s.autoCommitChan <- batch
						}
					}(logBatch),
				)
			}

			// 把新日志追加到批次中
			logBatch.Logs = append(logBatch.Logs, log)

			// 如果批次满了，就立即发送
			if len(logBatch.Logs) >= G_config.JobLogBatchSize {
				// 发送日志
				s.saveLogs(logBatch)
				// 清空logBatch
				logBatch = nil
				// 取消定时器
				commitTimer.Stop()
			}
		case timeoutBatch := <-s.autoCommitChan:
			// 判断过期批次是否仍是当前批次
			if timeoutBatch != logBatch {
				continue // 已经被提交的批次就跳过
			}

			// 把批次写入到mongo中
			s.saveLogs(logBatch)
			// 清空logBatch
			logBatch = nil
		}
	}
}

// Append 发送日志
func (s *LogSink) Append(jobLog *common.JobLog) {
	select {
	case s.logChan <- jobLog:
	default:
		// 队列满了就丢弃
	}
}
