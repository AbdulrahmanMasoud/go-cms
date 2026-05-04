package controllers

import (
	"log"
	"net/http"

	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/requests"
	UserServices "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/services"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/errors"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/html"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	userService UserServices.UserServiceInterface
}

func New() *Controller {
	return &Controller{
		userService: UserServices.New(),
	}
}

func (c *Controller) Register(context *gin.Context) {
	html.Render(context, http.StatusOK, "modules/user/html/register", gin.H{
		"title": "register",
	})
}

func (c *Controller) HandleRegister(context *gin.Context) {

	//validate
	var request requests.RegisterRequest

	if err := context.ShouldBind(&request); err != nil {

		errors.Init()
		errors.SetFormErrors(err)

		context.JSON(http.StatusOK, gin.H{
			"errors": errors.Get(),
		})

		context.Redirect(http.StatusFound, "/register")
		return
	}

	user, err := c.userService.Create(request)

	if err != nil {
		context.Redirect(http.StatusFound, "/register")
		return
	}

	log.Printf("The User created succeffuly %s \n", user.Name)
	context.Redirect(http.StatusFound, "/")
}
