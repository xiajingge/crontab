package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TimeBeforeCond startTime小于某时间
// {“$lt”:timeStamp}
type TimeBeforeCond struct {
	Before int64 `bson:"$lt"`
}

// DeleteCond {"timePoint.StartTime":}
type DeleteCond struct {
	BeforeCond TimeBeforeCond `bson:"timePoint.startTime"`
}

// TimePoint 任务的执行时间
type TimePoint struct {
	StartTime int64 `bson:"startTime"`
	EndTime   int64 `bson:"endTime"`
}

// LogRecord 一条日志
type LogRecord struct {
	JobName   string    `bson:"jobName"`   // 任务名
	Command   string    `bson:"command"`   // shell命令
	Err       string    `bson:"err"`       // 脚本错误
	Content   string    `bson:"content"`   // 脚本输出
	TimePoint TimePoint `bson:"timePoint"` // 执行时间点
}

func main() {
	// 1. 链接数据库
	client := ConnToMongo(context.TODO(), "mongodb://10.0.0.11:27017")

	// 2. 选择数据库、选择表
	coll := client.Database("my_db").Collection("today")

	// 3. 删除开始时间早于当前时间的所有日志
	// delete({"timePoint.startTime":{"$lt":time.Now().Unix()}})

	delCond := &DeleteCond{
		BeforeCond: TimeBeforeCond{
			Before: time.Now().Unix(),
		},
	}

	result, err := coll.DeleteMany(context.TODO(), delCond)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("删除的行数: ", result.DeletedCount)
}

func ConnToMongo(ctx context.Context, url string) *mongo.Client {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err != nil {
		panic(err)
	}

	return client
}
