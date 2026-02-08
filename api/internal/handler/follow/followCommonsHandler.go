// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package follow

import (
	"net/http"

	"github.com/hjb2638/xiaoxiangquan/api/internal/logic/follow"
	"github.com/hjb2638/xiaoxiangquan/api/internal/svc"
	"github.com/hjb2638/xiaoxiangquan/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func FollowCommonsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FollowCommonsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := follow.NewFollowCommonsLogic(r.Context(), svcCtx)
		resp, err := l.FollowCommons(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
