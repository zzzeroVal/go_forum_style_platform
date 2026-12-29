package api

import (
	"net/http"
	"strings"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
)

func AuthMiddleware(next http.Handler, client proto.AuthServiceClient) http.Handler {
	/*
		#2 вот тут просто не мог понять как мне сделать чтобы в ServeHTTP были доступны resp и req
	*/
	return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		head := req.Header.Get("Authorization")
		if head == "" {
			resp.WriteHeader(http.StatusUnauthorized)
			return
		}
		data := strings.Split(head, " ")
		if len(data) != 2 {
			resp.WriteHeader(http.StatusBadRequest)
			return
		}
		if !strings.EqualFold(data[0], "bearer") || data[1] == "" {
			resp.WriteHeader(http.StatusBadRequest)
			return
		}
		_, err := client.CheckToken(req.Context(), &proto.CheckTokenRequest{JwtToken: data[1]}) // todo нужно обработать токен который к нам приходит
		if err != nil {
			resp.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(resp, req)
	})
}
