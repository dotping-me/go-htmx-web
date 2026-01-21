package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	InitDatabase() // Globally loads database
	defer DB.Close()

	e := gin.Default()
	e.LoadHTMLGlob("templates/*")

	// Routing
	e.GET("/", func(c *gin.Context) {

		// Gets List of ToDos
		todos := ReadToDoList()
		c.HTML(http.StatusOK, "index.html", gin.H{
			"todos": todos, // Populates HTML page
		})

	})

	e.POST("/todos", func(c *gin.Context) {
		title := c.PostForm("title")
		status := c.PostForm("status")

		id, _ := CreateToDo(title, status) // Handler for DB Query

		c.HTML(http.StatusOK, "todo.html", gin.H{
			"title":  title,
			"status": status,
			"id":     id,
		})
	})

	e.DELETE("/todos/:id", func(c *gin.Context) {
		param := c.Param("id")
		id, _ := strconv.ParseInt(param, 10, 64)

		DeleteToDo(id)
	})

	e.Run(":8080") // Listening!
}
