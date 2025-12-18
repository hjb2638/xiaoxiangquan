package svc

import (
	"github.com/hjb2638/xiaoxiangquan/rpc/voucher/internal/config"
	"github.com/hjb2638/xiaoxiangquan/rpc/voucher/internal/dao"
)

type ServiceContext struct {
	Config config.Config
	Dao    *dao.Dao
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		Dao:    dao.New(c),
	}
}
