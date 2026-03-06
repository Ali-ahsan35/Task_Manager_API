package models

import (
    "time"
    _ "github.com/mattn/go-sqlite3"
    "github.com/beego/beego/v2/client/orm"
)

func init() {
    orm.RegisterDataBase("default", "sqlite3", "./task.db")
    orm.RegisterModel(new(Task))
    orm.RunSyncdb("default", false, true)
}

type Task struct{
	Id int `orm:"pk;auto"`
	Title string `orm:"column(title);size(100)"`
	Description string `orm:"column(description);size(300)"`
	Done bool `orm:"column(done)"`
	CreatedAt time.Time `orm:"column(created_at);auto_now_add"`
}