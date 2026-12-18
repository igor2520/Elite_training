package main

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func dbError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "record not found")
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		fail(c, 409, "related record unavailable")
	default:
		log.Print("database operation failed")
		fail(c, 500, "internal server error")
	}
}

func newRouter(db *gorm.DB) *gin.Engine {
	r := baseRouter()
	api := r.Group("/api/v1")
	api.GET("/projects", listProjects(db))
	api.GET("/tasks", listTasks(db))
	api.GET("/tasks/:id", getTask(db))
	api.POST("/tasks", createTask(db))
	api.PUT("/tasks/:id", updateTask(db))
	api.DELETE("/tasks/:id", deleteTask(db))
	return r
}

func listProjects(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		projects := make([]Project, 0)
		if err := db.WithContext(c.Request.Context()).Order("id ASC").Find(&projects).Error; err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, projects)
	}
}

func listTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := db.WithContext(c.Request.Context()).Preload("Project").Order("id ASC")

		if status, hasStatus := c.GetQuery("status"); hasStatus {
			if !validStatus(status) {
				fail(c, 400, "invalid status")
				return
			}
			q = q.Where("status = ?", status)
		}

		if rawProjectID, hasProjectID := c.GetQuery("project_id"); hasProjectID {
			projectID, ok := positiveID(rawProjectID)
			if !ok {
				fail(c, 400, "invalid project_id")
				return
			}
			q = q.Where("project_id = ?", projectID)
		}

		tasks := make([]Task, 0)
		if err := q.Find(&tasks).Error; err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, tasks)
	}
}

func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}

		var task Task
		if err := db.WithContext(c.Request.Context()).Preload("Project").First(&task, id).Error; err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, task)
	}
}

func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest
		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)
		if title == "" {
			fail(c, 400, "title is required")
			return
		}

		task := Task{
			ProjectID: input.ProjectID,
			Title:     title,
			Priority:  input.Priority,
			Status:    "new",
		}

		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&task.Project, input.ProjectID).Error; err != nil {
				return err
			}
			return tx.Omit("Project").Create(&task).Error
		})
		if err != nil {
			dbError(c, err)
			return
		}
		c.JSON(201, task)
	}
}

func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}

		var input updateRequest
		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)
		if title == "" {
			fail(c, 400, "title is required")
			return
		}

		var task Task
		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&Task{}).Where("id = ?", id).Updates(map[string]any{
				"title":    title,
				"status":   input.Status,
				"priority": input.Priority,
			})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			return tx.Preload("Project").First(&task, id).Error
		})
		if err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, task)
	}
}

func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}

		result := db.WithContext(c.Request.Context()).Delete(&Task{}, id)
		if result.Error != nil {
			dbError(c, result.Error)
			return
		}
		if result.RowsAffected == 0 {
			fail(c, 404, "record not found")
			return
		}
		c.Status(204)
	}
}
