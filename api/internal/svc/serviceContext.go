// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/hjb2638/xiaoxiangquan/api/internal/config"
	"github.com/hjb2638/xiaoxiangquan/api/internal/dao"
	"github.com/hjb2638/xiaoxiangquan/api/internal/middleware"
	"github.com/hjb2638/xiaoxiangquan/library/rpcx"
	"github.com/hjb2638/xiaoxiangquan/rpc/blog/blog"
	"github.com/hjb2638/xiaoxiangquan/rpc/order/order"
	"github.com/hjb2638/xiaoxiangquan/rpc/shop/shop"
	"github.com/hjb2638/xiaoxiangquan/rpc/user/user"
	"github.com/hjb2638/xiaoxiangquan/rpc/voucher/voucher"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config                 config.Config
	Dao                    *dao.Dao
	UserRpc                user.User
	BlogRpc                blog.Blog
	OrderRpc               order.Order
	VoucherRpc             voucher.Voucher
	ShopRpc                shop.Shop
	RefreshTokenMiddleware rest.Middleware
	AuthMiddleware         rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	d := dao.New(c)
	return &ServiceContext{
		Config:                 c,
		Dao:                    d,
		UserRpc:                user.NewUser(rpcx.MustNewClient(c.UserRpc)),
		BlogRpc:                blog.NewBlog(rpcx.MustNewClient(c.BlogRpc)),
		OrderRpc:               order.NewOrder(rpcx.MustNewClient(c.OrderRpc)),
		VoucherRpc:             voucher.NewVoucher(rpcx.MustNewClient(c.VoucherRpc)),
		ShopRpc:                shop.NewShop(rpcx.MustNewClient(c.ShopRpc)),
		RefreshTokenMiddleware: middleware.NewRefreshTokenMiddleware(d.Redis).Handle,
		AuthMiddleware:         middleware.NewAuthMiddleware().Handle,
	}
}
