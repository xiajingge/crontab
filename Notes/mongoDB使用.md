# MongoDB使用



## 一、核心特性

- 文档数据库，基于二进制Json存储文档
- 高性能、高可用、直接加机器可以解决扩展性问题
- 支持丰富的CRUD操作，例如：聚合统计、全文检索、地理坐标检索



**文档数据库：**

> 无须提前创建表字段

```json
{
    name: "today",
    age: 26,
    status: "A",
    group: [ "news", "sports" ]
}
```





## 二、用法示例

**用法示例：选择database**

- 列举数据库：`show databases;`
- 选择数据库：`use my_db;`
- 结论：数据库无须创建，只是一个命名空间



**用法示例：创建collection**

- 列举数据表: `show collection;`
- 建立数据表: `db.createCollection(“my_collection”)`
- 结论：数据表schema free, 无需定义字段



**用法示例：插入document**

- `db.mycollection.insertOne({uid: 1000, name: “today”, likes:[“game”, “football”]})`
- 结论：
  - 任意嵌套层级的BSON(二进制的Json)
  - 文档ID(_id)是自动生成的，通常无需自己指定



**用法示例：查询document**

- `db.my_collection.find({likes:“football”, name:{$in:[“today”, “djt”]}}).sort({uid:1})`
- 结论：
  - 可以基于任意BSON层级过滤
  - 支持的功能与MySQL相当



**用法示例：更新document**

- `db.my_collection.updateMany({likes:“football”, $set:{name:“today”}})`
- 结论：
  - 第一个参数是过滤条件
  - 第二个参数是更新操作



**用法示例：删除document**

- `db.my_collection.deleteMany({name: “today”})`
- 参数是过滤条件



**用法示例：创建索引index**

- `db.my_collection.createIndex({uid: 1, name: -1})`
- 上面建立的索引是联合索引
- 可以指定建立索引时的正反顺序





## 三、MongoDB原理介绍

### 整体存储架构

- Mongod：单机版数据库
- Replica Set：复制集，由多个Mongod组成的高可用存储单元
- Sharding：分布式集群，由多个 Replica Set组成的可扩展集群



**Mongod架构**

![1703062821619](mongoDB使用.assets/1703062821619.png)

- 默认采用 Wired Tiger高性能存储引擎
- 基于 journaling log 宕机恢复，类比MySQL的redo log



**Replica Set架构**

<img src="mongoDB使用.assets/1703062945046.png" alt="1703062945046" style="zoom:50%;" />

- 至少3个节点组成，其中1个可以只充当arbiter
- 主从基于oplog复制同步, 类比MySQL binlog
- 客户端默认读写primary节点



**Sharding架构**

<img src="mongoDB使用.assets/1703063051289.png" alt="1703063051289" style="zoom:50%;" />

- mongos作为代理，路由请求到特定shard
- 3个mongd节点组成config server，保存数据元信息
- 每个shard是一个replica set, 可以无限扩容



**collection分片**

<img src="mongoDB使用.assets/1703063372588.png" alt="1703063372588" style="zoom:50%;" />

- Collection自动分裂成多个chunk
- 每个chunk被自动负载均衡到不同的shard
- 每个shard可以保证其上的chunk高可用





