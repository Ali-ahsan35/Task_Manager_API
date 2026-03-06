package controllers

import (
	"github.com/beego/beego/v2/server/web"
)

type TaskController struct {
	web.Controller
}

func (c *TaskController) GetAllTasks(){
	c.Ctx.WriteString("All the Tasks")
}

func (c *TaskController) ShowCreateForm(){
	c.Ctx.WriteString("Create a tasks")
}

func (c *TaskController) GetTasksByID(){
	id:=c.Ctx.Input.Param(":id")
	c.Ctx.WriteString("Get a specific task: "+id)
}