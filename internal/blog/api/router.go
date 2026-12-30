package api

import (
	"encoding/json"
	"net/http"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
	"github.com/zzzeroVal/go_forum_style_platform/internal/blog"
)

type credentialsRequest struct {
	// AuthorID int    `json:"author_id"`, #1 Мы его получаем после проверки JWT, а я хотел получать сразу
	Title string `json:"title"`
	Body  string `json:"body"`
}

type blogHandler struct {
	articlesService *blog.Service
}

func (h *blogHandler) createArticle(resp http.ResponseWriter, req *http.Request) {
	var article credentialsRequest
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&article)
	if err != nil {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	_, ok := req.Context().Value("userID").(int32)
	if !ok {
		resp.WriteHeader(http.StatusInternalServerError)
		return
	}
	resp.WriteHeader(http.StatusNotImplemented)
	return
}

func NewRouter(articlesService *blog.Service, client proto.AuthServiceClient) *http.ServeMux {
	handler := blogHandler{
		articlesService: articlesService,
	}
	createArticleHandler := AuthMiddleware(http.HandlerFunc(handler.createArticle), client)
	mux := http.NewServeMux()
	mux.Handle("POST /articles", createArticleHandler)
	return mux
}
