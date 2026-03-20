# 🏫 校享圈 — 校园生活服务平台

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![go-zero](https://img.shields.io/badge/go--zero-1.10.0-7C3AED?style=flat)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)
![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?style=flat&logo=mysql)
![Redis](https://img.shields.io/badge/Redis-7.0-DC382D?style=flat&logo=redis)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)

**Go 后端开发 · 独立项目 | 2025.11 — 2026.03**

</div>

---

## 📖 项目简介

**校享圈**是一个面向高校的本地生活服务平台，覆盖商户查询、福利券秒杀、社区互动、签到打卡等场景。基于 **go-zero** 微服务框架构建，拆分为用户、商户、福利券、订单、社区动态 5 个微服务，gRPC + Protobuf 通信，etcd 注册发现。

### 核心功能

- 👤 **用户系统**：手机验证码登录、用户信息管理、签到打卡
- 🏪 **商户系统**：商户信息查询、分类浏览、地理位置搜索
- 🎫 **福利券系统**：普通券、秒杀券（高并发场景）
- 🛒 **订单系统**：福利券下单、订单管理、一人一单限制
- 📝 **社区动态**：发布探店笔记、点赞、评论、关注 Feed 流

---

## 🛠️ 技术栈

| 技术 | 用途 |
|------|------|
| **Go 1.23+** | 主要编程语言 |
| **go-zero 1.10** | 微服务框架（API Gateway + RPC） |
| **gRPC + Protobuf** | 服务间通信与接口定义 |
| **MySQL 8.0** | 主数据库 |
| **Redis 7.0** | 缓存 / Session / 分布式锁 / 排行榜 |
| **etcd 3.5** | 服务注册与发现 |
| **Jaeger** | 分布式链路追踪 |
| **Prometheus + Grafana** | 指标监控与可视化 |
| **Docker Compose** | 一键编排部署 |

---

## 🏗️ 架构设计

```
┌─────────────────────────────────────────────────────────┐
│                    API Gateway (:8081)                    │
│          JWT 认证 · 请求路由 · 负载均衡                     │
└────────────────────────┬────────────────────────────────┘
                         │ gRPC
          ┌──────────────┼──────────────┬──────────────┐
          ↓              ↓              ↓              ↓
   ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐
   │ User RPC   │ │ Shop RPC   │ │Voucher RPC │ │ Order RPC  │
   │  (:8001)   │ │  (:8002)   │ │  (:8003)   │ │  (:8004)   │
   └──────┬─────┘ └──────┬─────┘ └──────┬─────┘ └──────┬─────┘
          │              │              │              │
          └──────────────┴──────────────┴──────────────┘
                         │              ┌────────────┐
                         │              │ Blog RPC   │
                         │              │  (:8005)   │
                         │              └──────┬─────┘
                         │                     │
          ┌──────────────┴─────────────────────┘
          ↓              ↓
   ┌────────────┐ ┌────────────┐
   │   MySQL    │ │   Redis    │
   │  (:3306)   │ │  (:6379)   │
   └────────────┘ └────────────┘
```

---

## 🔥 技术亮点

### 高并发福利券秒杀

针对开学季瞬时抢券场景，设计 **Redis Lua 原子化方案**将库存校验 → 资格校验 → 库存扣减合并为原子操作，配合数据库唯一索引兜底「一人一单」。压测 **800+ QPS 零超卖**，接口平均耗时 **<40ms**。

### 多级缓存体系与风险治理

**Cache-Aside** 旁路策略构建热点缓存，针对性落地：
- **空值缓存**（防穿透）
- **热点 Key 互斥锁**（防击穿）
- **随机过期打散**（防雪崩）

核心查询缓存命中率 **95%+**，DB 压力降低 **80%**。

### Redis 数据结构场景化选型

| 数据结构 | 场景 | 收益 |
|---------|------|------|
| Bitmap | 签到位图 | 相比 MySQL 行存节省 99% 空间，位运算高效统计连续签到 |
| ZSet | 点赞排行榜 & 关注 Feed 流 | O(logN) 复杂度，榜单查询 10ms 级 |

### 微服务治理与可观测性

- **双层认证**：JWT 网关认证 + 服务间用户上下文透传
- **AES-256-GCM** 加密用户上下文跨服务传递
- **Docker Compose** 一键编排全部服务
- 集成 **Prometheus + Jaeger** 全链路监控与分布式追踪

---

## 🚀 快速开始

### 前置要求

- Docker 20.10+
- Docker Compose 2.0+
- Go 1.23+（本地开发）

### 一键启动

```bash
# 1. 克隆项目
git clone https://github.com/hjb2638/xiaoxiangquan.git
cd xiaoxiangquan

# 2. 启动所有服务
./start.sh

# 3. 验证服务
curl http://localhost:8081/health
```

### 访问服务

| 服务 | 地址 | 说明 |
|------|------|------|
| **API Gateway** | http://localhost:8081 | RESTful API 入口 |
| **Grafana** | http://localhost:3000 | 监控面板 (admin/admin) |
| **Prometheus** | http://localhost:9090 | 指标数据 |
| **Jaeger UI** | http://localhost:16686 | 链路追踪 |
| **MySQL** | localhost:3306 | 数据库 (root/root) |
| **Redis** | localhost:6379 | 缓存 |
| **etcd** | localhost:2379 | 服务发现 |

---

## 📁 项目结构

```
.
├── api/                      # API Gateway
│   ├── internal/
│   │   ├── handler/         # HTTP 处理器
│   │   ├── logic/           # 业务逻辑
│   │   ├── middleware/      # 中间件（JWT 认证等）
│   │   ├── svc/             # 服务上下文
│   │   └── types/           # 类型定义
│   └── etc/                 # 配置文件
│
├── rpc/                      # RPC 微服务
│   ├── user/                # 用户服务
│   ├── shop/                # 商户服务
│   ├── voucher/             # 福利券服务
│   ├── order/               # 订单服务
│   └── blog/                # 社区动态服务
│
├── library/                  # 共享库
│   ├── auth/                # AES-256-GCM 加密
│   ├── rpcx/                # RPC 客户端封装
│   └── ...
│
├── deploy/                   # 部署配置
│   ├── mysql/init/          # 初始化 SQL
│   ├── prometheus/          # Prometheus 配置
│   └── grafana/             # Grafana 配置
│
├── docker-compose.yml        # Docker 编排
├── start.sh / stop.sh        # 启停脚本
└── Makefile                  # 构建命令
```

---

## 💻 本地开发

```bash
# 下载依赖
go mod download

# 编译所有二进制
./build-binaries.sh

# 构建 Docker 镜像
./build-docker.sh

# 运行测试
go test ./...
```

---

## 🗺️ 路线图

- [x] 用户、商户、福利券、订单、社区动态 5 大微服务
- [x] Redis Lua 秒杀方案
- [x] 多级缓存体系（Cache-Aside + 穿透/击穿/雪崩防护）
- [x] Bitmap 签到 + ZSet 排行榜
- [x] Docker Compose 一键部署
- [x] Prometheus + Jaeger 可观测性
- [ ] 前端界面（Vue 3）
- [ ] 微信小程序
- [ ] K8s 部署方案

---

## 📄 许可证

MIT License — 详见 [LICENSE](LICENSE) 文件

Copyright (c) 2025 XiaoXiangQuan

---

<div align="center">

**🏫 校享圈 — 让校园生活更便捷**

</div>
