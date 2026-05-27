package main

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func SetupRoutes(e *gin.Engine, logger *logrus.Logger, devMode bool) {
	_ = "STUB: not implemented"
	return
}

// Consume API is special, it accepts the url like `/api/namespace/q1,q2,q3`,
// while all other APIs forbid.

// NOTE: the route should be named /:namespace/:queues, but gin http-router reports conflict
// when mixing /:queue and /:queues together, :(

// Dead letter

// Public API group

func SetupAdminRoutes(e *gin.Engine, accounts gin.Accounts) { _ = "STUB: not implemented"; return }

// token's limit URI
