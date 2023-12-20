package main

import (
	"context"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"10.0.0.11:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		// handle error!
		fmt.Println(err)
		return
	}
	defer cli.Close()
	// 用于读写etcd的键值对
	kv := clientv3.NewKV(cli)

	// 网络交互有可能会超时，所以一般这种网络交互操作都会使用context作为它其中的一个参数，用于取消操作
	putResp, err := kv.Put(context.TODO(), "/cron/jobs/job1", "world", clientv3.WithPrevKV())
	if err != nil {
		fmt.Println("put kv error: ", err)
		return
	}

	fmt.Println(putResp.PrevKv)

}
