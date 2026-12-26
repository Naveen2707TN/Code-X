package publiccontroller

import (
	modal "backend/Modal"
	service "backend/Service"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"msg": "status up only",
	})
}

func Login_User(c *gin.Context){
	var user_details modal.User_Login
	err := c.ShouldBind(&user_details)
	if err != nil{
		c.JSON(403, gin.H{
			"err" : err,
		})
	}
	msg := service.Login_Service(user_details);

}