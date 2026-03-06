package routers

import (
	"task_manager_api/controllers"
	beego "github.com/beego/beego/v2/server/web"
)

func init() {
    beego.Router("/", &controllers.MainController{})
	beego.Router("/tasks", &controllers.TaskController{},"get:GetAllTasks")
	beego.Router("/tasks/create", &controllers.TaskController{},"get:ShowCreateForm")
	beego.Router("/tasks/:id", &controllers.TaskController{},"get:GetTasksByID")
}
