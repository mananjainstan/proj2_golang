
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Task struct {
	ID               int    `json:"id"`
	Description      string `json:"description"`
	CreatedTimestamp string `json:"createdTimestamp"`
}

func getHealth(c *gin.Context) {
	err := db.Ping()

	if err != nil {
		log.Printf("Error pinging MySQL database: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database connection failed",
		})
		return
	}

	log.Println("Successful ping")
	c.JSON(http.StatusOK, gin.H{
		"message": "Database connected successfully",
	})
}

func getTasks(c *gin.Context) {
	log.Println("Attempting query to Task table")

	rows, err := db.Query("SELECT id, description, created_timestamp FROM Tasks")
	if err != nil {
		log.Printf("Error querying Task table: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
		return
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var task Task

		err := rows.Scan(&task.ID, &task.Description, &task.CreatedTimestamp)
		if err != nil {
			log.Printf("Error converting rows: %s\n", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read tasks"})
			return
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Rows error: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// POST function to create a task
func createTask(c *gin.Context) {
	var input Task

	err := c.ShouldBindJSON(&input)
	if err != nil {
		log.Printf("Bad JSON error: %s\n", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if input.Description == "" {
		log.Println("Description is empty")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Description cannot be empty"})
		return
	}

	result, err := db.Exec(
		"INSERT INTO Tasks (description) VALUES (?)",
		input.Description,
	)

	if err != nil {
		log.Printf("Error inserting the task: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Reading ID failed: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task ID"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}


func idNotExist(id int) bool {
	var taskID int

	err := db.QueryRow(
		"SELECT id FROM Tasks WHERE id = ?",
		id,
	).Scan(&taskID)

	if err == sql.ErrNoRows {
		return true
	}

	if err != nil {
		log.Println("Error checking ID:", err)
		return true
	}

	return false
}

func deleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		log.Println("Invalid Id Format")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Id Format",
		})
		return
	}

	if idNotExist(id) {
		log.Println("Id does not exist")
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Id does not exist",
		})
		return
	}

	result, err := db.Exec(
		"DELETE FROM Tasks WHERE id = ?",
		id,
	)

	if err != nil {
		log.Printf("Error in deleting the Task: %s", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete task",
		})
		return
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to verify deletion",
		})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task deleted successfully",
	})
}


func getTaskById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		log.Println("Invalid Id Format")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Id must be a number",
		})
		return
	}

	var task Task

	err = db.QueryRow(
		"SELECT id, description, created_timestamp FROM Tasks WHERE id = ?",
		id,
	).Scan(&task.ID, &task.Description, &task.CreatedTimestamp)

	if err == sql.ErrNoRows {
		log.Println("Task does not exist")
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
		return
	}

	if err != nil {
		log.Printf("Error fetching the row from DB: %s\n", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch task",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}



 
	

func main() {
	router := gin.Default()

	// Docker MySQL configuration
	username := "root"
	password := "12345"
	host := "127.0.0.1"
	port := "3306"
	database := "sample"

	log.Println("Attempting to open MySQL connection")

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s",
		username, password, host, port, database,
	)

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error opening MySQL connection: %s", err.Error())
	}
	db = conn
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("MySQL connection failed: %s", err.Error())
	}

	log.Println("Successfully connected to Docker MySQL!")

	router.SetTrustedProxies(nil)

	router.GET("/health", getHealth)
	router.GET("/tasks", getTasks)
	router.GET("/tasks/:id", getTaskById)
	router.POST("/tasks", createTask)
	router.DELETE("/tasks/:id", deleteTask)


	err = router.Run(":8090")
	if err != nil {
		log.Fatal(err)
	}
}
