package master

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"gitee.com/taotao_today/crontab/crontab/common"
)

type ApiServer struct {
	httpServer *http.Server
}

var G_ApiServer *ApiServer

// 将任务保存到 ETCD 中
// POST job={"name":"job1","command":"echo hello","cronExpr":"*****"}
func handleJobSave(resp http.ResponseWriter, r *http.Request) {
	// 1. 解析post表单
	var job common.Job
	var postJob string
	var bytes []byte
	var err error
	var oldJob *common.Job
	err = r.ParseForm()
	if err != nil {
		goto ERR
	}
	// 2. 取出表单中的数据
	postJob = r.PostForm.Get("job")

	// 3. 反序列化job
	err = json.Unmarshal([]byte(postJob), &job)
	if err != nil {
		goto ERR
	}

	// 4. 保存到etcd
	oldJob, err = G_jobMgr.SaveJob(&job)
	if err != nil {
		fmt.Println(err)
		goto ERR
	}

	// 5. 返回正常应答 ({"code":0,"msg":"","data":{....}})
	bytes, err = common.BuildResp(0, "success", oldJob)
	if err == nil {
		resp.Write(bytes)
	}
	return
ERR:
	// 6. 异常返回
	bytes, err = common.BuildResp(-1, err.Error(), nil)
	if err == nil {
		resp.Write(bytes)
	}
}

// InitApiServer 初始化APIServer
func InitApiServer() (err error) {
	// 配置路由
	mux := http.NewServeMux()
	mux.HandleFunc("/job/save", handleJobSave)

	// 启动TCP监听
	listen, err := net.Listen("tcp", ":"+strconv.Itoa(G_config.APIPort))
	if err != nil {
		return
	}

	// 创建httpServer
	httpServer := &http.Server{
		ReadTimeout:  time.Duration(G_config.APIReadTimeout) * time.Millisecond,
		WriteTimeout: time.Duration(G_config.APIWriteTimeout) * time.Millisecond,
		Handler:      mux,
	}

	G_ApiServer = &ApiServer{httpServer: httpServer}

	// 启动服务端
	go httpServer.Serve(listen)
	return
}
