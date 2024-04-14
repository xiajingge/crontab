# etcd 协调服务

> go 生态中的 zookeper

## 一、功能介绍

核心特性：

- 将数据存储在集群中的高可用K-V存储（类似Redis）
- 允许应用实时监听存储中的K-V的变化
- 能容忍单点故障，能够应对网络分区



重量级用户：

- K8S：
  - 服务发现
  - 集群状态存储
  - 配置同步
- Cloud Foundry
  - 集群状态存储
  - 配置同步
  - 分布式锁



## 二、etcd原理介绍

**抽屉理论：**

- 一个班上有60个人；
- 有一个秘密，告诉给班上的随机31个人；
- 那么随便挑30个人，里面肯定有一个人知道秘密



**etcd与Raft的关系**

- Raft是强一致的集群日志同步算法
- etcd是一个分布式KV存储的开源项目
- etcd利用Raft算法在集群中同步K-V 



**大多数模型 quorum**

- 集群需要 2N+1 节点
- 调用者将写入请求发送给leader
- leader将日志实时复制(Replication)给 follower
- 复制给 N+1 节点后，本地提交，返回客户端，应答写入成功

> 实时复制，写入性能差：1000次每秒

- leader 周期性通知 follower 完成提交

> 一阶段：
>
> - leader 将修改复制给大多数阶段就可以返回应答客户端，通知提交成功
>
> 二阶段：
>
> - leader 异步周期性通知 follower 同步



**Raft日志概念**

- replication：日志在leader生成，向follower复制，达到各个节点的日志序列最终一致
- term：任期，重新选举产生的leader，其term单调递增
- log index：日志行在日志序列的下标



**Raft异常安全**

- 选举leader需要半数以上节点参加
- 节点commit日志最多的允许选举为leader
- commit日志同样多，则term、index越大的允许选举成leader



> Raft保证：
>
> - 提交成功的请求，一定不会丢
> - 各个节点的数据将最终一致



**交互协议**

- 通用的 HTTP+Json协议，性能低效
- SDK内置GRPC协议，性能高效



## 三、重要特性

- 底层存储是按key有序排列，可以顺序遍历
- 因为key有序，所以etcd天然支持按目录结构高效遍历
- 支持复杂事务，提供类似if…then…else…的事务能力
- 基于租约机制实现key的TTL过期



**key有序存储：**

> 存储引擎是按key有序排列的：
>
> 例如，下面三个key，etcd并不知道它是目录，只知道他们是字符串，但是因为etcd的key有序存储的特性，所以相同前缀的key会排列在一起	
>
> - /config/database
> - /feature-flags/verbost-logging
> - /feature-flags/redesign



获取子目录内容，只需要seek到不大于/feature-flags/的第一个key，开始向后Scan即可



**MVCC多版本控制**

- Put /key1 value1    -> revision=1
- Put /key2 value2    -> revision=2
- Put /key1 value3    -> revision=3

> 提交版本(revision)在etcd中单调递增
>
> 同key维护多个历史版本，用于实现watch机制：虽然上面操作覆盖了key1，但是value1同样留在etcd中
>
> 历史版本过多，可以通过执行compact命令完成删减



**监听KV变化**

通过watch机制，可以监听某个key，或者某个目录(key前缀)的连续变化

- 常用于分布式系统的配置分发、状态同步



**watch工作原理：**

1. SDK监听 key=a 从revision=1开始监听
2. etcd会在内存中建立一个watcher，立即扫描历史revision，发现感兴趣的key
3. etcd推送变化



**lease租约：**

1. SDK通过Grant调用，创建租约
2. etcd返回租约ID
3. SDK携带 lease ID put key 到存储引擎中
4. 当租约过期时，etcd就会删除这个过期的 key
5. 当然 SDK可以通过keepalive续租，让这个key不过期



## 四、etcd命令行使用

**etcd服务启动：**

```bash
# 如果不加参数，则默认监听 localhost
nohup ./etcd --listen-client-urls 'http://0.0.0.0:2379' --advertise-client-urls 'http://0.0.0.0:2379' &
```



**etcdctl:**

```bash
etcdctl put "/cron/jobs/job1" "{...job1}"
etcdctl put "/cron/jobs/job2" "{...job2}"

etcdctl get "/cron/jobs/job1"
etcdctl del "/cron/jobs/job1"

# 范围查询
etcdctl get "/cron/jobs/" --prefix


# watch
etcdctl watch "/cron/kill/"  --prefix
```

