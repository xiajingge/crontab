package worker

import (
	"context"
	"os/exec"
	"time"

	"gitee.com/taotao_today/crontab/crontab/common"
)

type Executor struct {
}

var G_executor *Executor

func InitExecutor() {
	G_executor = &Executor{}
	return
}

func (e Executor) ExecutorJob(info *common.JobExecuteInfo) {
	go func() {
		result := &common.JobExecuteResult{
			ExecuteInfo: info,
			Output:      make([]byte, 0),
		}

		// 首先获取分布式锁

		// 记录任务开始时间
		result.StartTime = time.Now()
		// 执行Shell命令
		cmd := exec.CommandContext(context.TODO(), "C:\\Program Files\\Git\\bin\\bash.exe", "-c", info.Job.Command)

		// 执行并捕获输出
		output, err := cmd.CombinedOutput()

		result.Output = output
		result.Err = err
		// 记录任务结束时间
		result.EndTime = time.Now()
		// 任务执行完成后，把执行结果返回给Scheduler, Scheduler会从executing Table中删除掉执行记录
		G_scheduler.PushJobResult(result)
	}()
}
