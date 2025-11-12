# go elastic example

# 介绍
使用go的elastic库来完成的前后端模糊搜索功能示例

# 工具
## 后端
- connectrpc.com/connect：与前端通信
- connectrpc.com/cors：解决浏览器跨域
- google.golang.org/protobuf： API定义
- buf：生成go的api
- sqlc：与Postgres数据库交互
- github.com/elastic/go-elasticsearch/v9：go的es交互工具

## 前端
- react-ts
- vite
- @connectrpc/connect: 与后端通信
- @connectrpc/connect-web: 与后端通信

# 快速入门
## 先决条件
1. go >=1.25.1
2. node.js >=22
3. docker >= 18
4. postgres >= 12
5. elastic-search >= 8
6. elastic-kibana >= 8
7. pgsync
8. buf
9. redis

## 运行

### 基础设施

> 将`example.com`替换为你的地址
> 
> 将`password`替换为更安全的密码

1. elastic
    ```shell
    docker compose -f infrastructure/elastic.yaml up -d
    ```
2. postgres
    ```shell
    docker compose -f infrastructure/postgres/compose.yaml up -d
    ```
3. redis
    ```shell
    docker compose -f infrastructure/redis/compose.yaml up -d
    ```
4. pgsync
    ```shell
    docker compose -f infrastructure/pgsync/compose.yaml up -d
    ```

### 后端

> 将`example.com`替换为你的地址

```shell
go mod tidy
go run .
```

### 前端
```shell
pnpm i
pnpm dev

```

## 测试

> 将`example.com`替换为你的地址


elastic search：
```shell
export ELASTICSEARCH_URL="http://example.com:9200"
curl -X GET $ELASTICSEARCH_URL/products/_search -H 'Content-Type: application/json' -d'
{
  "query": {
    "match": {
      "product_name": "苹果"
    }
  },
  "size": 10 
}
'
```
![img.png](images/img.png)

后端：
```shell
curl -v -X POST http://localhost:8080/api.product.v1.ProductService/GetProduct -H 'Content-Type: application/json' -d'
{
  "name": "手机",
  "index": "products"
}
'
```
![img_2.png](images/img_2.png)

前端：
![img_1.png](images/img_1.png)

# 参考资料
1. https://www.elastic.co/docs/reference/elasticsearch/clients/go/installation
1. https://www.elastic.co/docs/reference/elasticsearch/clients/go/examples
2. https://pgsync.com/env-vars/
2. https://pgsync.com/tutorial/multiple-schemas-in-single-config/
3. https://hub.docker.com/_/postgres
