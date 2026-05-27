package handlers

import (
	"github.com/gin-gonic/gin"
)

const (
	ThrottleActionConsume = "consume"
	ThrottleActionProduce = "produce"
)

func Throttle(action string) gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}
