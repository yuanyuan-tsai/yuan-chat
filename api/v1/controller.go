package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// For the convenience of joint debugging between the front-end and back-end,
// all network status codes returned here are http.StatusOK (200).

func JsonBack(c *gin.Context, ret int, msg string, data interface{}) {
	if ret == 0 {
		if data != nil {
			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  msg,
				"data": data,
			})
		} else {
			c.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  msg,
			})
		}
	} else if ret == -1 {
		// system error
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  msg,
		})
	} else if ret == -2 {
		// user error
		c.JSON(http.StatusOK, gin.H{
			"code": 400,
			"msg":  msg,
		})
	}
}
