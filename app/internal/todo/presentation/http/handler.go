package http

import (
    nethttp "net/http"

    "github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler() *Handler {
    return &Handler{}
}

// TODO一覧
func (h *Handler) List(c *gin.Context) {
    c.JSON(nethttp.StatusOK, gin.H{
        "todos": []gin.H{
            {
                "id":        1,
                "title":     "Goを学ぶ",
                "completed": false,
            },
        },
    })
}

// TODO詳細
func (h *Handler) Get(c *gin.Context) {
    c.JSON(nethttp.StatusOK, gin.H{
        "id":        c.Param("id"),
        "title":     "Goを学ぶ",
        "completed": false,
    })
}

// TODO作成
func (h *Handler) Create(c *gin.Context) {
    c.JSON(nethttp.StatusCreated, gin.H{
        "message": "TODOを作成しました（仮）",
    })
}

// TODO更新
func (h *Handler) Update(c *gin.Context) {
    c.JSON(nethttp.StatusOK, gin.H{
        "id":      c.Param("id"),
        "message": "TODOを更新しました（仮）",
    })
}

// TODO削除
func (h *Handler) Delete(c *gin.Context) {
    c.JSON(nethttp.StatusOK, gin.H{
        "id":      c.Param("id"),
        "message": "TODOを削除しました（仮）",
    })
}