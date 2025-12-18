package svc

import (
	"github.com/hjb2638/xiaoxiangquan/library/rpcx"
	"github.com/hjb2638/xiaoxiangquan/rpc/order/internal/config"
	"github.com/hjb2638/xiaoxiangquan/rpc/order/internal/dao"
	"github.com/hjb2638/xiaoxiangquan/rpc/order/internal/utils"
	"github.com/hjb2638/xiaoxiangquan/rpc/voucher/voucher"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

type ServiceContext struct {
	Config           config.Config
	Dao              *dao.Dao
	IDGen            *utils.IDGenerator
	VoucherRpcClient voucher.Voucher
}

func NewServiceContext(c config.Config) *ServiceContext {
	rds := redis.MustNewRedis(c.RpcServerConf.Redis.RedisConf)
	return &ServiceContext{
		Config:           c,
		Dao:              dao.New(c),
		IDGen:            utils.NewIDGenerator(rds),
		VoucherRpcClient: voucher.NewVoucher(rpcx.MustNewClient(c.VoucherRpc)),
	}
}
