# 短链接项目

## 搭建项目的骨架

1. 建库建表

新建发号器表
```sql
CREATE TABLE `sequence` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `stub` varchar(1) NOT NULL,
  `timestamp` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_uniq_stub` (`stub`)
) ENGINE=MyISAM DEFAULT CHARSET=utf8 COMMENT = '序号表';
```

新建长链接短链接映射表
```sql
CREATE TABLE `short_url_map` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `create_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `create_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建者',
    `is_del` tinyint UNSIGNED NOT NULL DEFAULT '0' COMMENT '是否删除：0正常1删除',
    
    `lurl` varchar(2048) DEFAULT NULL COMMENT '长链接',
    `md5` char(32) DEFAULT NULL COMMENT '长链接MD5',
    `surl` varchar(11) DEFAULT NULL COMMENT '短链接',
    PRIMARY KEY (`id`),
    INDEX(`is_del`),
    UNIQUE(`md5`),
    UNIQUE(`surl`)
)ENGINE=INNODB DEFAULT CHARSET=utf8mb4 COMMENT = '长短链映射表';
```

2. 搭建go-zero框架的骨架

2.1 编写`api`文件，使用goctl命令生成代码
```api
syntax = "v1"

info(
    title: "短链接项目"
    author: "promisedawn"
    email: "810234022@qq.com"
    version: 1.0
)

type ConvertReq {
    LongUrl string `json:"long_url"`
}

type ConvertResp {
    ShortUrl string `json:"short_url"`
}

type ShowReq {
    ShortUrl string `json:"short_url"`
}

type ShowResp {
    LongUrl string `json:"long_url"`
}

service shortener-api {
    @handler Convert
    post /convert(ConvertReq) returns(ConvertResp)
    
    @handler Show
    get /:short_url(ShowReq) returns(ShowResp)
}
```

2.2 根据api生成代码
```bash
goctl api go -api shortener.api -dir .
```

3. 根据数据表生成model层代码
```bash
goctl model mysql datasource -url="root:yyc060118@tcp(127.0.0.1:3306)/db1" -table="short_url_map" -dir="./model"

goctl model mysql datasource -url="root:yyc060118@tcp(127.0.0.1:3306)/db1" -table="sequence" -dir="./model"
```

4. 下载项目依赖
```bash
go mod tidy
```

5. 运行项目
```bash
go run shortener.go
```
看到如下输出则项目运行成功
```bash
Starting server at 0.0.0.0:8888...
```

6. 修改配置结构体和yaml配置文件
注意：两边一定要对齐!!! 两边一定要对齐!!! 两边一定要对齐!!!

## 参数校验
在go-zero框架中使用validator包
```bash
go get github.com/go-playground/validator/v10
```

```go
import "github.com/go-playground/validator/v10"
```

## 查看短链接

### 缓存版

有两种方式：
1. 使用自己实现的缓存，        surl -> lurl，能够节省缓存空间，缓存数据量小
2. 使用go-zero框架自带的缓存， surl -> 数据行，不需要自己实现，开发量小

这里使用第2中方案：
1. 添加缓存配置
    - 配置文件
    - 配置config结构体
2. 删除旧的model层代码
    - 删除 shorturlmapmodel.go
3. 重新生成model层代码
```bash
goctl model mysql datasource -url="root:yyc060118@tcp(127.0.0.1:3306)/db1" -table="short_url_map" -dir="./model" -c
```
4. 修改svccontext层代码

#### 引入redis缓存带来的问题

1. 缓存怎么设置
    - 根据数据量设置内存大小，内存淘汰策略LRU，移除最近最少使用的key
2. 如果解决缓存击穿问题
    - 使用singleflight合并请求,go-zero内置的缓存已经实现
3. 如何解决缓存穿透问题
    -  布隆过滤器
        - a. 基于内存版本，服务重启后就没了，所以每次重启都要重新加载一下已有的短链接
        - b. 基于Redis版本
项目中采用b方案，go-zero内置了bloom.Filter
	